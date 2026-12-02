# AWS

OpenTofu layout for the web server. Two stacks:

| Stack | State | Survives teardown |
| --- | --- | --- |
| `infra/bootstrap` | Local file on the machine that applied it | Yes. State bucket, GitHub OIDC provider, deploy role, ECR repository, Route 53 zone, ACM certificate, budget, image-tag parameter |
| `infra/app` | S3 bucket from bootstrap, locked with an S3 lockfile (`use_lockfile`, no DynamoDB) | No. VPC, subnets, security groups, the OpenVPN peering, load balancer, ECS service, log group, the alias record, and the private saves bucket |

Account `457504029722`, region `us-west-2`. The provider refuses any other account. The account is a Sign up for AWS (new) free plan today, and that plan cannot use `us-west-2`. Upgrade it to a paid plan before bootstrap. Bootstrap is applied by hand with an administrator key. After that, GitHub Actions assumes `gonetlogo-github-deploy` through OIDC. There are no long-lived AWS keys in the repository.

The task is Fargate on Graviton, 2 vCPU and 4 GB, one task, `linux/arm64`. The image is also pushed for `linux/amd64`. Graviton is the cheaper of the two sizes the Dockerfile already builds. Sessions are in memory in that one process, so the service stays at one task. A second task would split clients. The container entrypoint already sets `-addr 0.0.0.0:8080` and `-log-format json`. The task sets `GONETLOGO_PRODUCTION=1`, `GONETLOGO_MAX_SESSIONS=32`, `GONETLOGO_LOG_LEVEL=debug`, `GONETLOGO_ALLOWED_ORIGINS=https://gonetlogo.app.sapienexmachina.si`, and `GONETLOGO_SHUTDOWN_TIMEOUT=20s`. Fargate's stop timeout is 30 seconds, and the load balancer waits 30 seconds before the task is signaled. The load balancer idle timeout is 300 seconds. The server pings websockets every 10 seconds and the page heartbeats every 15 seconds. `GET /healthz` is the target-group check. The image has no shell, so there is no in-container probe. `/tmp` is the task's 20 GB ephemeral disk.

The app README's note about 32 sessions on a 2 GB task still applies; this task is 4 GB. With 2048 CPU units, memory may be 4096 to 16384 in 1024 MiB steps in `infra/app/variables.tf`.

## Cost

Prices checked against the public AWS list for us-west-2 on 2026-11-11. A month is taken as 730 hours. This is a list-price sketch, not a bill.

**Torn down** (bootstrap only): about **$0.50 to $1 per month**.

| Piece | About |
| --- | --- |
| Route 53 hosted zone | $0.50 |
| ECR storage for a handful of images | a few cents |
| S3 state, ACM, IAM, SSM, the budget (the first two budgets are free) | a few cents |

**Running** (app stack up, one task): about **$90 to $100 per month**, plus the zone.

| Piece | About |
| --- | --- |
| Fargate 2 vCPU and 4 GB, ARM, always on | $58 |
| Application load balancer hourly charge, plus a small amount of capacity at low traffic | $18 to $22 |
| Public IPv4: two on the load balancer and one on the task, at $0.005 per hour | $11 |
| Logs, data transfer under the free 100 GB, the zone | $1 to $2 |

There is no NAT gateway. A NAT gateway would be about $32 per month per availability zone before any data. Tearing the app stack down stops the Fargate, load balancer, public IPv4, and log charges. Bringing it back does not change the GoDaddy records.

A monthly AWS budget of $20 (before credits) emails when actual or forecasted usage crosses that line. Left running, this stack passes $20 well before the end of the month. Torn down, it stays under it.

## Upgrade to a paid plan before bootstrap

This account is a Sign up for AWS (new) free plan. Two controls on that plan block this stack. Both were confirmed on the account. The target region stays `us-west-2`.

- The free plan is pinned to a home region, `us-east-2`. Its service control policy denies regional APIs everywhere else, so `us-west-2` is denied outright.
- `iam:*Provider*` is denied, so the GitHub OIDC provider cannot be created.

Upgrade the account to a paid plan before the first bootstrap apply. Free-plan credits carry over. Until that upgrade, bootstrap cannot create the zone, the certificate, ECR, or the OIDC provider, in `us-west-2` or otherwise.

A paid plan can still have a spend limit. Near that limit, AWS denies `elasticloadbalancing:CreateLoadBalancer`, `ecs:CreateService`, and `ecr:CreateRepository`. The $20 budget in this stack is an email, not that cap. Raise the spend limit for any month the app stack stays up, or tear the app stack down first.

Credits do not make the running stack free. The budget ignores credits, so the mail still arrives while credits are paying the bill. AWS sends a confirmation link to `budget_email` before any alert. Open that link.

## One-time bootstrap

Do this only after the account is on a paid plan. Install OpenTofu `1.13.9` (the pin is `infra/.opentofu-version`). From a shell whose AWS credentials are an administrator in account `457504029722`:

```bash
cd infra/bootstrap
tofu init
tofu apply
```

Keep `terraform.tfstate` from that directory somewhere private. It is gitignored. It is the only record of the bucket, the role, the zone, and the certificate. A later apply in this directory does not reset the image tag; that value is ignored after the first write.

`tofu output -raw deploy_role_arn` is the role ARN.

`tofu output -json name_servers` is four Route 53 name servers for the zone `app.sapienexmachina.si`.

The apply also requests a certificate for `gonetlogo.app.sapienexmachina.si` and writes its validation CNAME into that zone. That record is not copied to GoDaddy. Other applications can later use other names in the same zone.

A bootstrap that was already applied for the zone `gonetlogo.sapienexmachina.si` is replaced by this apply. The new zone is created first, the new certificate and its validation record are written there, and then the old certificate and the old zone are removed. `force_destroy` on the zone deletes the old validation CNAME with it. GoDaddy was not delegated to the old zone, so nothing there has to be edited before the replacement. After the apply, use the new name servers.

### GoDaddy, once

In the `sapienexmachina.si` zone, add NS records for the host `app`, one for each name server from the output. Leave the apex (`@`) and `www` records as they are. They keep serving the existing site. If GoDaddy already has an A, CNAME, or NS record on `app`, remove it first. A name cannot be delegated and also be a CNAME. Do not add a record for `gonetlogo` at GoDaddy. That name is an alias inside the delegated zone.

Delegation is the only GoDaddy edit. After it propagates, ACM marks the certificate Issued on its own. Check it with:

```bash
aws acm describe-certificate \
  --certificate-arn "$(tofu output -raw certificate_arn)" \
  --region us-west-2 \
  --query 'Certificate.Status' \
  --output text
```

To have OpenTofu wait (up to 45 minutes) instead of polling:

```bash
tofu apply -var='wait_for_certificate=true'
```

The default of `wait_for_certificate` stays `false`, so a later bootstrap apply does not sit on DNS. The validation CNAME remains in the zone either way. ACM needs that record to stay for renewal. Destroying the app stack does not remove it.

Accept the budget confirmation mail sent to `budget_email` (`jphelps@iaip.com` unless you change `infra/bootstrap/variables.tf`).

### GitHub

Repository **variable** (Settings → Secrets and variables → Actions → Variables), not a secret:

| Name | Value |
| --- | --- |
| `AWS_DEPLOY_ROLE_ARN` | `deploy_role_arn` from the bootstrap output |

Environment name: `production`. The role trusts only this subject:

`repo:razrman@1226040/GoNetLogo@1423386498:environment:production`

GoNetLogo was created on 2026-10-17. Repositories created after 2026-07-15 put the owner id and the repository id in the OIDC subject. The older string `repo:razrman/GoNetLogo:environment:production` does not match tokens this repository issues. `github_subject` in `infra/bootstrap/variables.tf` is the one line to change if a failed assume-role shows a different subject.

On the environment:

- Add a required reviewer.
- Allow deployment from the branches you open pull requests from, from `main`, and from tags matching `[0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9]-[0-9][0-9]`. "All branches" plus that tag pattern is the setting that lets pull-request plans, Infra up, Infra down, and tag deploys all assume the role. The required reviewer is the gate. A tag deploy or an Infra down run that fails immediately with an environment protection error is missing the tag or the branch on that list.

No other repository variables or secrets are required.

## Bring the app up

After the certificate status is `ISSUED` and the GitHub variable exists:

Actions → **Infra up** → Run workflow.

Or locally, with the deploy role or an administrator:

```bash
cd infra/app
tofu init
tofu apply
```

That creates the network, the peering to the account default VPC, the load balancer, the ECS service, the log group, and an alias A record at `gonetlogo.app.sapienexmachina.si` aimed at the load balancer. Port 80 redirects to 443. The load balancer has deletion protection off.

Until an image tag has been published, the service is created at desired count 0, because the SSM parameter still says `bootstrap` and that image does not exist. The first tag deploy starts the task. After that, the parameter holds the real tag, and a later Infra up starts the last image without another deploy.

The alias is updated in the same apply that creates the load balancer. The load balancer's own DNS name changes every time the app stack is created. GoDaddy does not. Clients use `https://gonetlogo.app.sapienexmachina.si`. The load balancer security group allows `allowed_cidrs` (default `0.0.0.0/0`, public) on ports 80 and 443. The load balancer itself is IPv4-only, so there is no IPv6 (`::/0`) rule and no AAAA record.

Infra up fails with a missing-certificate error if it runs before ACM has issued the certificate. Wait for `ISSUED` and run it again.

## OpenVPN peering

`peer_openvpn` defaults to false, so Infra up creates no peering. When set to true, Infra up creates `aws_vpc_peering_connection.openvpn` from this VPC (`10.20.0.0/16`, tag Name=`gonetlogo`) to the account default VPC (`172.31.0.0/16`), with `auto_accept` and tag Name=`openvpn-gonetlogo`. It adds a route for `10.20.0.0/16` on the default VPC main route table, and a return route for `172.31.0.0/16` on every route table in this VPC (the main table and `gonetlogo-public`). Destroy removes those routes, then the peering, then the VPC.

The peering APIs are on `gonetlogo-github-deploy` only after `infra/bootstrap` is applied by hand. Until that apply, Infra up fails with AccessDenied on `CreateVpcPeeringConnection`.

`razrman/openvpn-infra` used to create this same connection. Apply that repo's change that drops the peering before the first Infra up here. Otherwise the route `10.20.0.0/16` already exists and this apply stops. Order:

1. Apply `infra/bootstrap` in this repo (the new peering permissions).
2. Apply the openvpn-infra change that deletes `aws_vpc_peering_connection.gonetlogo` and its routes. That repo keeps pushing `10.20.0.0/16` to VPN clients.
3. Merge this change and run Infra up.

Set `peer_openvpn` to true and apply to create the peering. Setting it back to false and applying removes the routes and the peering.

## Saved models

Shipped files in `models/gnl` and `models/library` stay in the image and are not written. Save stores a person's copy in S3 at `s3://gonetlogo-saves-<account>/users/<id>/<Name (N)>.nlogox`. The task role `gonetlogo-ecs-task` can list, get, put, and delete only under `users/`. The server rejects an id that is not a single safe path segment, so one browser cannot address another person's prefix. The bucket is private, blocks public access, has versioning, and uses SSE-S3. `GONETLOGO_SAVES_BUCKET` on the task is the bucket name.

These permissions are not on the live deploy role until bootstrap is applied by hand. Infra up fails with AccessDenied on the bucket or the task role until that apply.

From a machine with administrator credentials:

```bash
cd infra/bootstrap
tofu apply
```

Then GitHub Actions → **Infra up**. That creates `gonetlogo-saves-<account>`, the task role, and a task definition that sets `GONETLOGO_SAVES_BUCKET`. The image that is already running ignores the new variable.

Then deploy the image that contains this server, with a release tag or Actions → **Deploy**. Deploy copies the running task definition and swaps the image, so the bucket name and the task role stay. Deploying the image before Infra up leaves the new server without the variable, and saves fall back to the container disk until Infra up runs.

`force_destroy` is off. Infra down stops if the bucket still has objects, including old versions. Empty `gonetlogo-saves-<account>` in the console, including versions, only when those models should be deleted, then run Infra down again.

Locally, leave `GONETLOGO_SAVES_BUCKET` unset. Saves go to `data/saves/`, or to `GONETLOGO_SAVES_DIR` when that is set. Tests use a temporary directory.

## Deploy

Push a tag `YYYYMMDD-XX`, for example `20261111-03`. The Deploy workflow checks out that tag, assumes the role, and stops immediately if the ECS service is not `ACTIVE`, with the message to run Infra up first. Otherwise it builds `linux/amd64` and `linux/arm64`, pushes the tag and the commit sha to ECR, writes the tag to SSM, registers a new task definition revision, and waits until the service is stable on that revision. A rolled-back deployment fails the job.

To deploy any branch or tag for testing, open Actions, pick Deploy, choose Run workflow, and select the branch or tag in "Use workflow from" (or type it in the `ref` input, which wins when set). A release tag `YYYYMMDD-XX` is deployed under its own name; any other ref is deployed as `<ref>-<short sha>`, for example `feat-widgets-1a2b3c4`. The production environment must allow that branch (see the environment's deployment branch policy).

A deploy drops in-memory sessions. The circuit breaker rolls a bad image back to the previous revision.

ECR keeps the last 10 images and scans on push (basic scanning, not Inspector). Tags are mutable so a failed deploy of the same tag can be pushed again.

## Tear the app down

Actions → **Infra down** → type `destroy` in the confirm box.

Or:

```bash
cd infra/app
tofu destroy
```

One destroy removes the peering and its routes, the VPC, subnets, security groups, load balancer, target group, listeners, ECS cluster and service, log group, the ALB access-log bucket, and the alias record. Before OpenTofu runs, Infra down deletes any peering on the gonetlogo VPC that this state does not own, and the routes that target it. That is the connection openvpn-infra used to create. Left in place, it makes `DeleteVpc` fail with DependencyViolation. A peering this state owns is left for OpenTofu, which removes its routes and then the peering before the VPC. The log bucket has `force_destroy` set, so a non-empty bucket does not stop the destroy. The saves bucket does not: destroy stops while `gonetlogo-saves-<account>` still has objects or versions. Empty it, including versions, only when those models should be deleted. Destroy waits up to 20 minutes for Fargate network interfaces to release. There is no deletion protection to turn off. CloudWatch logs for the service are deleted with the log group.

Left in place: the state bucket and the app state file, the OIDC provider, the deploy role, the hosted zone and its NS and certificate-validation records, the certificate, the ECR images, the budget, and the image tag. The hostname stops resolving until the next Infra up, which writes a new alias at the new load balancer. GoDaddy is not edited.

A tag pushed while the stack is down fails the Deploy workflow before the image build.

## Change who can connect

Edit `allowed_cidrs` in `infra/app/variables.tf` to change who can reach the load balancer, for example to a single `/32` if you want it locked down again. The default is `0.0.0.0/0` (public). Merge that change, or apply locally, then run Infra up. The security group updates in place. Tasks are not replaced. An empty list is rejected. IPv6 is not advertised: the load balancer uses `ip_address_type = "ipv4"`.

CPU, memory, the log level, the session cap, and the allowed origin are the other defaults in that file. Changing them and running Infra up registers a new task definition and rolls the service. The next image deploy copies whatever task definition is running, so apply infra changes before you rely on the next tag to carry them.

## Full teardown

Destroy the app stack first. Then delete every version in the state bucket, then destroy bootstrap. Bootstrap destroy removes the zone (the GoDaddy NS records then point nowhere; delete them), the certificate, the images, the role, and the bucket.

```bash
cd infra/app
tofu destroy

BUCKET=gonetlogo-tfstate-457504029722
aws s3api list-object-versions --bucket "$BUCKET" --output json \
  | jq -r '.Versions[]?, .DeleteMarkers[]? | [.Key, .VersionId] | @tsv' \
  | while IFS="$(printf '\t')" read -r key version; do
      aws s3api delete-object --bucket "$BUCKET" --key "$key" --version-id "$version"
    done

cd ../bootstrap
tofu destroy
```

Remove the four NS records for host `app` at GoDaddy after the zone is gone.

## Pull requests

A pull request that touches `infra/` or these workflows runs `tofu fmt -check` and `tofu validate` on both stacks. `tofu plan` for the app stack runs only when the pull request is from this repository and `AWS_DEPLOY_ROLE_ARN` is set. Forks, and this repository before the variable exists, skip the plan instead of failing. The plan job uses the production environment, so a required reviewer approves it before AWS is called. If you mark checks as required, require fmt and validate. The plan job is skipped until the variable exists, and a skipped required check can block a merge.

Bootstrap is not planned in GitHub. An empty local state on the runner would ask to create the bucket again.

## What the role can do

The deploy role's trust policy is `sts:AssumeRoleWithWebIdentity` for the one subject above and audience `sts.amazonaws.com`. Its policies cover the state bucket, pushing to the `gonetlogo` ECR repository and reading that repository's tags, the `gonetlogo` ECS cluster and service, registering task definitions and listing their tags, passing `gonetlogo-ecs-execution` to ECS, the image-tag parameter, the VPC and load balancer APIs in us-west-2 (including describe, `ec2:CreateRoute` and `ec2:DeleteRoute` on any route table in the region, and `elasticloadbalancing:ModifyLoadBalancerAttributes`, which turns access logs on), VPC peering (`ec2:CreateVpcPeeringConnection`, `AcceptVpcPeeringConnection`, `DeleteVpcPeeringConnection`, `DescribeVpcPeeringConnections`, `ModifyVpcPeeringConnectionOptions`, and `CreateTags` on the connection), the `gonetlogo-alb-logs-<account>` bucket (create, policy, lifecycle, encryption, public-access block, and the object deletes `force_destroy` uses), the log group, reading the certificate, and changing records in this hosted zone. The peering actions are in `infra/bootstrap` and are not on the live role until that stack is applied by hand. The role cannot delete the hosted zone, the certificate, or the ECR repository, and it cannot edit its own trust policy. The task has no task role. The server does not call AWS.

The load balancer writes access logs to `s3://gonetlogo-alb-logs-<account>/alb/`. S3 expires them after `access_log_retention_days` (default 90). `./scripts/top-ips.sh` reads that bucket.

Registering a task definition is granted on `*`. ECS does not accept a task-definition ARN for that action. Only `ecs:UpdateService` on `gonetlogo` can point a service at a revision.

## Troubleshooting

- **AssumeRole failed.** The workflow job must set `environment: production`. The trusted subject is `repo:razrman@1226040/GoNetLogo@1423386498:environment:production`.
- **AccessDenied on a us-west-2 API, or on CreateOpenIDConnectProvider.** The account is still on the free plan. Upgrade to a paid plan, which keeps the credits, and apply bootstrap again.
- **AccessDenied on CreateLoadBalancer or CreateService.** The account spend limit is in the way. Raise it, or you are near it.
- **App apply cannot find a certificate.** The certificate is not `ISSUED` yet. Finish the NS delegation and wait, or run bootstrap with `-var='wait_for_certificate=true'`.
- **Deploy says the app stack is not up.** Run Infra up. A destroyed service is not `ACTIVE`.
- **Tasks fail to pull.** The task needs its public address and outbound 443. The image architecture must include the task architecture. The deploy pushes both.
- **Unhealthy targets.** The task security group allows 8080 only from the load balancer. The check is `GET /healthz` and expects 200. The log group is `/ecs/gonetlogo`.
