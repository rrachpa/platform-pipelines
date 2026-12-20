# Adoption guide

How a service team moves onto the shared pipeline, and the reference for
every input, secret and permission.

## Rollout plan for a new service

1. **Start with test + security on pull requests only.** Nothing is published,
   so there is no risk. Fix what the gates find.
2. **Add the image workflow with `push: false`.** The image is built and
   scanned on every PR.
3. **Turn on `push` for `main`.** Images are now signed and attested in GHCR.
4. **Add dev deploys (`mode: commit`).** Register the Argo CD Application.
5. **Add production (`mode: pull-request`)** behind a GitHub Environment with
   required reviewers.
6. **Make the checks required** in branch protection so nothing merges
   around the gates.

## Permissions

Reusable workflows can only use the permissions the caller grants. Set the
workflow default to `contents: read` and grant more per job:

| Job | Permissions |
| --- | --- |
| test, quality | `contents: read` |
| security | `contents: read`, `security-events: write` |
| image | `contents: read`, `packages: write`, `id-token: write`, `attestations: write`, `security-events: write` |
| deploy | `contents: write`, `pull-requests: write` |

## Secrets

| Secret | Used by | Required |
| --- | --- | --- |
| `SNYK_TOKEN` | security | No. Snyk is skipped without it; Trivy still gates. |
| `SONAR_TOKEN` | quality | No. Analysis is skipped without it. |
| `SONAR_HOST_URL` | quality | Only for self-hosted SonarQube (defaults to SonarCloud). |
| `REGISTRY_USERNAME`, `REGISTRY_PASSWORD` | image | Only for registries other than GHCR. |
| `GITOPS_TOKEN` | deploy | Only when manifests live in a different repository. |

## Inputs

### reusable-test.yml

| Input | Default | Notes |
| --- | --- | --- |
| `language` | (required) | `go`, `python` or `node` |
| `working-directory` | `.` | |
| `go-version-file` | `go.mod` | Go version comes from the module file |
| `python-version` | `3.12` | |
| `node-version` | `22` | |
| `coverage-threshold` | `70` | `0` disables the gate |

Output: `coverage` (percent).

### reusable-security-scan.yml

| Input | Default | Notes |
| --- | --- | --- |
| `working-directory` | `.` | |
| `fail-on-severity` | `CRITICAL` | Comma-separated; only fixable findings fail |
| `report-severity` | `CRITICAL,HIGH,MEDIUM` | What goes into the Security tab |
| `upload-sarif` | `true` | |

### reusable-code-quality.yml

| Input | Default | Notes |
| --- | --- | --- |
| `working-directory` | `.` | |
| `project-key` | `<owner>_<repo>` | |
| `organization` | empty | Set for SonarCloud |
| `wait-for-quality-gate` | `true` | Fails the job when the gate fails |

### reusable-container.yml

| Input | Default | Notes |
| --- | --- | --- |
| `context` | `.` | |
| `dockerfile` | `Dockerfile` | Relative to the repo root |
| `image-name` | `<owner>/<repo>` | |
| `registry` | `ghcr.io` | |
| `push` | `true` | Set `false` for pull requests |
| `fail-on-severity` | `CRITICAL` | |
| `build-args` | empty | Newline-separated |

Outputs: `image`, `digest`, `image-ref` (`image@digest`).

### reusable-gitops-deploy.yml

| Input | Default | Notes |
| --- | --- | --- |
| `environment` | (required) | GitHub Environment; add reviewers to gate it |
| `image` | (required) | From the image job |
| `digest` | (required) | From the image job; validated as `sha256:<64 hex>` |
| `overlay-path` | (required) | Directory with `kustomization.yaml` |
| `kustomize-image-name` | (required) | The `images[].name` to update |
| `gitops-repository` | this repo | |
| `gitops-branch` | `main` | |
| `mode` | `pull-request` | `commit` for dev, `pull-request` for prod |

## Running the GitOps side locally

GHCR packages are private by default. Make the package public (Package
settings > Change visibility) or add an image pull secret before the cluster
can pull it.

```bash
kind create cluster --name platform
kubectl create namespace argocd
kubectl apply -n argocd -f https://raw.githubusercontent.com/argoproj/argo-cd/stable/manifests/install.yaml
kubectl create namespace argo-rollouts
kubectl apply -n argo-rollouts -f https://github.com/argoproj/argo-rollouts/releases/latest/download/install.yaml
kubectl apply -n argocd -f examples/sample-app/deploy/argocd/applications.yaml

# Watch a blue-green release (needs the kubectl argo rollouts plugin)
kubectl argo rollouts get rollout sample-app -n sample-app-dev --watch
```

Production promotes manually once analysis passes:

```bash
kubectl argo rollouts promote sample-app -n sample-app-prod
```

## Troubleshooting

- **"Resource not accessible by integration"** — the calling job is missing a
  permission from the table above.
- **SARIF upload fails on pull requests from forks** — forks get a read-only
  token; set `upload-sarif: false` for fork PRs or accept the skipped upload.
- **Production PR is not created** — enable *Allow GitHub Actions to create and
  approve pull requests* in Settings > Actions > General, or pass a
  `GITOPS_TOKEN`.
- **Dev deploy push is rejected** — branch protection on `main` blocks the bot.
  Allow GitHub Actions to bypass, use `mode: pull-request` for dev too, or keep
  manifests in a separate GitOps repository.
- **Deploy commit does not trigger another pipeline run** — intentional.
  Pushes made with `GITHUB_TOKEN` do not start workflows, which prevents loops.
