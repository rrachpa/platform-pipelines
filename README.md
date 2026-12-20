# platform-pipelines

[![sample-app](https://github.com/rrachpa/platform-pipelines/actions/workflows/sample-app.yml/badge.svg)](https://github.com/rrachpa/platform-pipelines/actions/workflows/sample-app.yml)
[![lint-workflows](https://github.com/rrachpa/platform-pipelines/actions/workflows/lint-workflows.yml/badge.svg)](https://github.com/rrachpa/platform-pipelines/actions/workflows/lint-workflows.yml)

Reusable GitHub Actions workflows that give any service a hardened CI/CD
pipeline in about 50 lines of YAML: tests with a coverage gate, dependency,
secret and misconfiguration scanning, static analysis, a scanned and
**signed** container image with SBOM and provenance, and **GitOps**
promotion through Argo CD with blue-green releases.

Teams call the templates instead of writing their own pipelines, so security
and quality standards are set once, in one place, and every service inherits
them by default.

## Pipeline

```mermaid
flowchart LR
    subgraph CI["GitHub Actions (reusable workflows)"]
        T[Test<br/>lint, race, coverage gate]
        S[Security<br/>Trivy fs + Snyk]
        Q[Quality<br/>SonarQube gate]
        I[Image<br/>build, Trivy scan,<br/>push, cosign sign,<br/>SBOM + provenance]
        D[Deploy dev<br/>commit digest]
        P[Deploy prod<br/>open PR + approval]
        T --> I
        S --> I
        Q --> I
        I --> D --> P
    end
    subgraph Git["Git (desired state)"]
        O[(Kustomize overlays)]
    end
    subgraph K8s["Kubernetes"]
        A[Argo CD<br/>sync + self-heal]
        R[Argo Rollouts<br/>blue-green + analysis]
        K[Kyverno<br/>verify signature]
    end
    D --> O
    P --> O
    O --> A --> R
    K -. admission .- R
```

Every gate fails closed. A pull request runs everything except publishing, so
with required status checks on `main`, a change that would break the release cannot merge.

| Stage | Workflow | What blocks the build |
| --- | --- | --- |
| Test | [`reusable-test.yml`](.github/workflows/reusable-test.yml) | Lint errors, failing tests, data races, coverage below the threshold |
| Security | [`reusable-security-scan.yml`](.github/workflows/reusable-security-scan.yml) | Fixable CRITICAL vulnerabilities, leaked secrets, IaC misconfigurations |
| Quality | [`reusable-code-quality.yml`](.github/workflows/reusable-code-quality.yml) | Failed SonarQube quality gate |
| Image | [`reusable-container.yml`](.github/workflows/reusable-container.yml) | Fixable CRITICAL vulnerabilities in the built image (checked **before** push) |
| Deploy | [`reusable-gitops-deploy.yml`](.github/workflows/reusable-gitops-deploy.yml) | Environment protection rules (required reviewers for production) |

## Use it in your service

```yaml
# .github/workflows/ci.yml in any repository
name: ci
on:
  push: { branches: [main] }
  pull_request:

permissions:
  contents: read

jobs:
  test:
    uses: rrachpa/platform-pipelines/.github/workflows/reusable-test.yml@v1
    with:
      language: go            # go | python | node
      coverage-threshold: 70

  security:
    uses: rrachpa/platform-pipelines/.github/workflows/reusable-security-scan.yml@v1
    permissions: { contents: read, security-events: write }
    secrets: inherit

  image:
    needs: [test, security]
    uses: rrachpa/platform-pipelines/.github/workflows/reusable-container.yml@v1
    permissions:
      contents: read
      packages: write
      id-token: write
      attestations: write
      security-events: write
    with:
      push: ${{ github.event_name != 'pull_request' }}

  deploy-dev:
    if: github.ref == 'refs/heads/main'
    needs: image
    uses: rrachpa/platform-pipelines/.github/workflows/reusable-gitops-deploy.yml@v1
    permissions: { contents: write, pull-requests: write }
    with:
      environment: dev
      image: ${{ needs.image.outputs.image }}
      digest: ${{ needs.image.outputs.digest }}
      overlay-path: deploy/overlays/dev
      kustomize-image-name: my-service
      mode: commit
```

A complete working consumer lives in this repo:
[`sample-app.yml`](.github/workflows/sample-app.yml) builds and ships
[`examples/sample-app`](examples/sample-app). See the
[adoption guide](docs/adoption.md) for every input, secret and permission.

## What makes it production-grade

- **Deploy by digest, never by tag.** The image workflow outputs
  `image@sha256:...`, and that is the only thing written to Git, so what was
  scanned is exactly what runs.
- **Scan before push.** The image is built locally and scanned first. A
  vulnerable image never reaches the registry.
- **Keyless signing.** cosign signs through GitHub OIDC, so there are no
  signing keys to rotate or leak. The certificate names the shared
  workflow, so one [Kyverno policy](examples/policies/kyverno-verify-images.yaml)
  trusts every service built with it and rejects everything else.
- **SBOM and SLSA provenance** are attached to every image as attestations.
- **The pipeline never touches the cluster.** It writes to Git; Argo CD
  pulls. CI holds no cluster credentials, and manual `kubectl` drift is
  reverted by self-heal.
- **Blue-green with automated analysis.** Argo Rollouts brings up the new
  version behind a preview Service and checks it before switching traffic.
  Failed analysis aborts the rollout; the previous version stays up for an
  instant rollback.
- **Least privilege everywhere.** Read-only default token, per-job
  permissions, `persist-credentials: false`, and every third-party action
  pinned to a full commit SHA (Dependabot keeps the pins current).
- **The templates are tested too.** [`lint-workflows.yml`](.github/workflows/lint-workflows.yml)
  runs actionlint and shellcheck on every workflow and validates every
  Kubernetes manifest against its schema, CRDs included.
- **Versioned like a library.** Consumers pin `@v1`. Tagging `v1.4.0`
  publishes a release and moves `v1` ([versioning](docs/versioning.md)).

## Repository layout

```text
.github/
  workflows/
    reusable-test.yml            # lint, tests, coverage gate (go/python/node)
    reusable-security-scan.yml   # Trivy fs + optional Snyk, SARIF upload
    reusable-code-quality.yml    # SonarQube/SonarCloud quality gate (optional)
    reusable-container.yml       # build, scan, push, sign, SBOM, provenance
    reusable-gitops-deploy.yml   # bump digest in a Kustomize overlay
    sample-app.yml               # example consumer
    lint-workflows.yml           # tests for the templates themselves
    release.yml                  # vX.Y.Z release + floating vX tag
  dependabot.yml
examples/
  sample-app/                    # Go service, Dockerfile, deploy manifests
    deploy/base/                 # Argo Rollout (blue-green), Services, analysis, PDB
    deploy/overlays/{dev,prod}/  # per-environment config + image digest
    deploy/argocd/               # Argo CD Applications
  policies/                      # Kyverno signature verification
docs/
  adoption.md                    # inputs, secrets, permissions, rollout
  design-decisions.md            # why it is built this way
  versioning.md
scripts/
  set-owner.sh                   # fill in your GitHub owner after forking
```

## Try it

1. Fork or push this repo, then run `./scripts/set-owner.sh <your-github-username>`.
2. In **Settings > Actions > General**, enable *Allow GitHub Actions to create
   and approve pull requests*. The production step opens its PR with the
   workflow token and needs this.
3. Push to `main`. The `sample-app` workflow tests, scans, builds, signs and
   commits the new digest to the dev overlay, then opens the production PR.
4. Optional: in **Settings > Environments**, create `production` with
   yourself as a required reviewer to see the approval gate.
5. Optional: add `SNYK_TOKEN` and `SONAR_TOKEN` secrets to enable those
   gates. Without them the jobs skip with a notice.
6. Optional, to see the GitOps side: install Argo CD and Argo Rollouts on any
   cluster (kind works) and apply
   `examples/sample-app/deploy/argocd/applications.yaml`.

Everything in CI runs on free GitHub-hosted runners for public repositories.

## License

[MIT](LICENSE)
