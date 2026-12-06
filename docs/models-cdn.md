# Models and MIDI on the CDN

Model files and the Pianoroll and PianorollV2 folder menu can change without a Docker build or a task deploy. The bytes live in the landing bucket `sapienexmachina-landing-457504029722` (us-west-2) and are served at `https://app.sapienexmachina.si/assets/`. CloudFront's `/assets/*` behavior uses the CachingOptimized policy, which ignores query strings and honors `Cache-Control` between one second and one year. Cache busting is therefore a new object key, not a query parameter.

S3 is the source of truth for GoNetLogo content: extra models, MIDI files and groups, and the manifests. Git carries the stock NetLogo library in `models/library/` and the copies that are baked into the image. Production uses those image copies only when a CDN fetch fails.

Upload the files to the bucket, under `assets/models/...` and `assets/midi/<group>/...`, then run Reindex models from `main` (Actions → Reindex models). The workflow is `workflow_dispatch` only. It rebuilds the manifests in the bucket and backfills missing `sha256/` objects. There is no repo change, no pull request, and no deploy. The site serves the new catalog after the manifest cache expires (60 seconds).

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

## Reindex the bucket

```bash
AWS_PROFILE=gonetlogo scripts/reindex-bucket.sh
scripts/reindex-bucket.sh --apply-repo
scripts/reindex-bucket.sh --no-upload
```

This downloads `assets/models/` (not the `sha256/` keys), hashes every file, rewrites `assets/models/manifest.json`, lists `assets/models/sha256/` once, and uploads any missing `sha256/` object plus the manifest. It then rebuilds each `assets/midi/<slug>/manifest.json` from the `.mid` keys in that folder, and rebuilds `assets/midi/manifest.json` from the folder names.

Labels already in the group manifest are kept. A folder that is new in the bucket is appended, in sorted order, with the label set to the slug. A folder that is gone is dropped. The six built-in labels live in the committed `assets/midi/manifest.json`, so a reindex does not rename "fox trot" or "Joplin" unless that file is edited.

The objects you upload keep the cache headers from that upload. The script sets these headers on the objects it writes:

| Object | Header |
| --- | --- |
| `assets/models/manifest.json` | `public, max-age=60` |
| `assets/models/sha256/<hash>` | `public, max-age=31536000, immutable` |
| `assets/midi/**/manifest.json` | `public, max-age=300` |

The Reindex models workflow runs only when someone starts it from `main` (Actions → Reindex models). It checks out `main` and runs `reindex-bucket.sh` with no extra flags. Upload the files to the bucket first. When the run finishes, the new manifests are in the bucket and the site serves them. There is no repo change, no pull request, and no deploy.

`--apply-repo` copies `assets/models/gnl/` onto `models/gnl/` in a local checkout and deletes repo files in `models/gnl/` that are not in the bucket. It does not copy `models/library`. If the bucket's `gnl/` prefix is missing or empty, `models/gnl/` is left alone. The workflow never passes this flag. Publishing does not go through git.

`scripts/upload-midi-manifest.sh` still rebuilds one group's file list. It also refreshes the top-level group manifest the same way. `AWS_PROFILE` overrides the profile. When `AWS_PROFILE` is unset, that script still uses the `gonetlogo` profile.

## What lives where

- **Bucket.** Source of truth for GoNetLogo models, extra models, MIDI files and groups, and the manifests. Upload under `assets/models/...` and `assets/midi/<group>/...`, then run Reindex models.
- **`models/library/` in git.** The stock NetLogo Models Library. Local dev and `cmd/modelcheck` read it from disk. The image includes it, and production uses that copy only when a CDN fetch fails.
- **Image fallback.** The image contains `models/gnl` and `models/library` from git at build time. Production uses those only when a catalog or file fetch fails. Reindex models does not update them. Changing the fallback is a normal commit and a deploy, which is separate from publishing to the bucket. `assets/midi/` is not copied into the image.
- **Repo MIDI mirror.** `assets/midi/` in git is a copy of `s3://sapienexmachina-landing-457504029722/assets/midi/`. S3 remains authoritative. The site still serves the files from the CDN. After uploading or removing files in the bucket (and after Reindex models has rebuilt the manifests), refresh the repo copy with `AWS_PROFILE=gonetlogo aws s3 sync s3://sapienexmachina-landing-457504029722/assets/midi/ assets/midi/` and commit it. Keep the exact filenames; they include spaces and apostrophes. `reindex-bucket.sh` and the Reindex models workflow only rewrite and upload manifests. They do not add, remove, or upload `.mid` files, and they do not change git.
- **Empty catalog.** Reindex refuses to publish when the models prefix is empty, and `--apply-repo` will not empty `models/gnl` in that case.

## Pianoroll and PianorollV2 folders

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

`gonetlogo-github-deploy` trusts only `repo:razrman@1226040/GoNetLogo@1423386498:environment:production`. Reindex models does not use the production environment, so that role will not assume. A failed assume-role log shows the subject that was presented if the id form above is wrong.

Set the repository variable `AWS_MODELS_SYNC_ROLE_ARN` to the role ARN. Alternatively set the secrets `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY`. When neither is set, the workflow skips the upload and exits successfully.

The role needs, on bucket `sapienexmachina-landing-457504029722`:

| Action | Resource |
| --- | --- |
| `s3:ListBucket` | the bucket, prefix `assets/models/` and `assets/midi/` |
| `s3:GetObject`, `s3:PutObject` | `arn:aws:s3:::sapienexmachina-landing-457504029722/assets/models/*` |
| `s3:GetObject`, `s3:PutObject` | `arn:aws:s3:::sapienexmachina-landing-457504029722/assets/midi/*` |

Reindex lists those prefixes, reads the objects, and puts the manifests and any missing `sha256/` object. It does not delete bucket objects. The sha256 backfill is one `ListBucket` of `assets/models/sha256/` and a `PutObject` for each hash that is not already there.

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
