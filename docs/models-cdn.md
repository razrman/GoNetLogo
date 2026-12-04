# Models and MIDI on the CDN

Model files and Pianoroll's folder menu can change without a Docker build or a task deploy. The bytes live in the landing bucket `sapienexmachina-landing-457504029722` (us-west-2) and are served at `https://app.sapienexmachina.si/assets/`. CloudFront's `/assets/*` behavior uses the CachingOptimized policy, which ignores query strings and honors `Cache-Control` between one second and one year. Cache busting is therefore a new object key, not a query parameter.

Upload the files to the bucket, then run Reindex models. The workflow rebuilds the manifests in the bucket and backfills missing `sha256/` objects. When that run finishes, the site serves the new catalog after the manifest cache expires (60 seconds). It does not commit, push, or open a pull request.

Git can still replace the bucket. `scripts/sync-models.sh`, and the Sync models workflow, upload the repo tree.

| Way | What you do | What changes |
| --- | --- | --- |
| Upload, then reindex | Put the files in the bucket, then run Reindex models | Manifests and missing `sha256/` objects in the bucket. The site serves them. |
| Repo to bucket | `scripts/sync-models.sh`, or a push to `main` that touches `models/` or `assets/` | The git tree replaces the bucket's model files. |

`scripts/reindex-bucket.sh --apply-repo` is for a local checkout. The script always rewrites the manifests in that tree, and the flag also copies the bucket's `models/gnl` there, so you can commit both. The workflow does not pass that flag.

## What the server does

`GONETLOGO_MODELS_CDN` chooses the catalog.

| Value | Effect |
| --- | --- |
| unset, and `GONETLOGO_PRODUCTION` is not on | Disk. This is local dev, tests, and `cmd/modelcheck`. |
| unset, and `GONETLOGO_PRODUCTION` is `1`, `true`, `yes`, or `on` | `https://app.sapienexmachina.si/assets/` |
| `on`, `true`, `1`, `yes` | That same default URL |
| an `http://` or `https://` URL | That prefix. Plain HTTP is accepted only for localhost. |
| `off`, `false`, `0`, `no`, `local`, `disabled` | Disk, including in production |

The catalog is `<base>models/manifest.json`. Each entry has `path`, `sha256`, and `size`. `version` is the sha256 of that list. The server fetches `<base>models/sha256/<sha256>` (cached for a year) and, if that object is missing or the hash does not match, `<base>models/<path>` (cached for five minutes). A failed catalog fetch, or a failed file fetch, uses the copy in the image (`MODELS_DIR`, `/models` in the container). `cmd/modelcheck` does not read this variable. It opens the path it was given.

The Open browser uses the catalog when the fetch works, so a model deleted from the bucket disappears from the menu. A catalog that cannot be fetched lists the image instead. The server keeps the catalog in memory for 30 seconds.

Companion files next to a CDN model (images, includes) are cached under the task's temp directory for that load, so `bitmap:import` and `__includes` see the CDN bytes. `models/library` in git is still the unmodified upstream snapshot. The server does not write the bucket back into that directory.

Turn the CDN off for a local server with `GONETLOGO_MODELS_CDN=off`. Point a dev server at the public catalog with `GONETLOGO_MODELS_CDN=https://app.sapienexmachina.si/assets/`.

## Repo to bucket

```bash
AWS_PROFILE=gonetlogo scripts/sync-models.sh
scripts/sync-models.sh --no-upload
scripts/sync-models.sh --dry-run
```

`AWS_PROFILE` is optional. Unset, the AWS CLI uses its usual credentials. `MODELS_BUCKET` overrides the bucket name.

The script hashes `models/gnl/`, `models/library/`, root `*.nlogo` / `*.nlogox` / `*.nlogo3d` / `*.nlogox3d` files, and companion files under those trees. It skips `.go` and `.md`. It writes `assets/models/manifest.json`, uploads changed files to both the relative key and `models/sha256/<hash>`, and deletes relative keys that the previous manifest listed and the repo no longer has. It does not delete `models/sha256/` objects, and it does not delete anything outside `assets/models/` except that it also uploads `assets/midi/**/manifest.json` (JSON only, no `--delete`, so the `.mid` objects stay).

An empty local tree is refused, so a bad checkout cannot publish an empty catalog.

Cache-Control:

| Object | Header |
| --- | --- |
| `assets/models/manifest.json` | `public, max-age=60` |
| `assets/models/<path>` | `public, max-age=300` |
| `assets/models/sha256/<hash>` | `public, max-age=31536000, immutable` |
| `assets/midi/**/manifest.json` | `public, max-age=300` |

The Sync models workflow runs on a push to `main` that touches `models/` or `assets/`. It does not build an image. Until AWS is configured it prints a note and exits successfully.

## Reindex the bucket

```bash
AWS_PROFILE=gonetlogo scripts/reindex-bucket.sh
scripts/reindex-bucket.sh --apply-repo
scripts/reindex-bucket.sh --no-upload
```

This downloads `assets/models/` (not the `sha256/` keys), hashes every file, rewrites `assets/models/manifest.json`, and uploads any missing `sha256/` object plus the manifest. It then rebuilds each `assets/midi/<slug>/manifest.json` from the `.mid` keys in that folder, and rebuilds `assets/midi/manifest.json` from the folder names.

Labels already in the group manifest are kept. A folder that is new in the bucket is appended, in sorted order, with the label set to the slug. A folder that is gone is dropped. The six built-in labels live in the committed `assets/midi/manifest.json`, so a reindex does not rename "fox trot" or "Joplin" unless that file is edited.

The Reindex models workflow runs only when someone starts it from `main` (Actions → Reindex models). It checks out `main` and runs `reindex-bucket.sh` with no extra flags. Upload the files to the bucket first. When the run finishes, the new manifests are in the bucket and the site serves them. The workflow does not change git.

`--apply-repo` is for a checkout on your machine. It copies `assets/models/gnl/` onto `models/gnl/` and deletes repo files in `models/gnl/` that are not in the bucket. It does not copy `models/library`. If the bucket's `gnl/` prefix is missing or empty, `models/gnl/` is left alone. Commit the result yourself if you want those bytes in git. The workflow never passes this flag.

`scripts/upload-midi-manifest.sh` still rebuilds one group's file list. It also refreshes the top-level group manifest the same way. `AWS_PROFILE` overrides the profile. When `AWS_PROFILE` is unset, that script still uses the `gonetlogo` profile.

## Conflicts

- **`models/gnl`.** Upload a file to the bucket and run Reindex models, and the site serves the bucket copy. A later sync uploads the git tree and replaces that file. Finish one of those before starting the other. To copy the bucket's `models/gnl` into git, run `scripts/reindex-bucket.sh --apply-repo` locally and commit the result.
- **`models/library`.** Git is the source of truth. `--apply-repo` does not copy it. A library file replaced only in the bucket is served until the next sync, which uploads the git file again. Change library models by editing git, not the bucket. The files stay the unmodified upstream snapshot.
- **Manifests.** Reindex writes the manifests in the bucket from the objects that are there. Sync uploads the manifests from `main`. A sync after a bucket-only edit republishes git's tree.
- **MIDI rolls.** The `.mid` objects are not in git. Sync and reindex upload JSON only. Deleting a roll is a bucket change. Reindex rewrites that group's file manifest and the group menu in the bucket. `--apply-repo` also leaves those JSON files in the working tree. The workflow does not commit them.
- **Empty catalog.** Sync refuses to publish when the local tree has no model files. Reindex refuses to publish when the models prefix is empty, and `--apply-repo` will not empty `models/gnl` in that case.

## Pianoroll folders

`assets/midi/manifest.json` is the folder menu:

```json
{
  "groups": [
    {"slug": "foxtrot", "label": "fox trot"}
  ]
}
```

Order is the menu order. The first group is the default. Setup calls `midi:groups`, which returns `[label slug]` pairs, and fills the folder chooser with `set-chooser-items`. The file list is still `midi:files` on `midi/<slug>`. If `assets/midi/manifest.json` cannot be fetched, the menu is the built-in six: fox trot, jazz, ragtime, blues, Joplin, unclassified. A missing per-group file manifest still uses that group's short built-in list.

## What to configure

Nothing in this repository holds credentials.

Prefer OIDC. Create a role that trusts `token.actions.githubusercontent.com` with audience `sts.amazonaws.com` and this subject, which is the form this repository issues for a job on `main` that does not set a GitHub environment:

```
repo:razrman@1226040/GoNetLogo@1423386498:ref:refs/heads/main
```

`gonetlogo-github-deploy` trusts only `repo:razrman@1226040/GoNetLogo@1423386498:environment:production`. These workflows do not use the production environment, so that role will not assume. A failed assume-role log shows the subject that was presented if the id form above is wrong.

Set the repository variable `AWS_MODELS_SYNC_ROLE_ARN` to the role ARN. Both workflows use it. Alternatively set the secrets `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY`. When neither is set, the workflows skip the upload and exit successfully.

The role needs, on bucket `sapienexmachina-landing-457504029722`:

| Action | Resource |
| --- | --- |
| `s3:ListBucket` | the bucket, prefix `assets/models/` and `assets/midi/` |
| `s3:GetObject`, `s3:PutObject`, `s3:DeleteObject` | `arn:aws:s3:::sapienexmachina-landing-457504029722/assets/models/*` |
| `s3:GetObject`, `s3:PutObject` | `arn:aws:s3:::sapienexmachina-landing-457504029722/assets/midi/*` |

`s3:DeleteObject` on `assets/models/*` is what removes a relative key the repo no longer has. The sync does not delete `assets/midi/*` objects. Reindex also calls `s3:HeadObject` through `s3api head-object`, which S3 authorizes as `s3:GetObject`.

Object layout:

```
s3://sapienexmachina-landing-457504029722/assets/models/manifest.json
s3://sapienexmachina-landing-457504029722/assets/models/<path relative to models/>
s3://sapienexmachina-landing-457504029722/assets/models/sha256/<sha256>
s3://sapienexmachina-landing-457504029722/assets/midi/manifest.json
s3://sapienexmachina-landing-457504029722/assets/midi/<slug>/manifest.json
s3://sapienexmachina-landing-457504029722/assets/midi/<slug>/<file>.mid
```

The public URLs are the same keys under `https://app.sapienexmachina.si/`. No task-definition change is required for the running service: `GONETLOGO_PRODUCTION=1` already selects the default CDN. Set `GONETLOGO_MODELS_CDN` on the task only to point somewhere else or to turn it off.
