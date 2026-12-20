# Design decisions

Short records of the choices that shape this repository, and what was
traded away for each.

## 1. Reusable workflows instead of composite actions

**Decision:** each stage is a reusable workflow (`workflow_call`).

**Why:** reusable workflows own their jobs, runners, permissions, timeouts and
environments, so the platform team controls the whole stage, not just a
series of steps. They also appear as separate jobs in the run graph, which
makes failures easy to find.

**Trade-off:** callers must grant permissions explicitly, and nesting is
limited. Composite actions would be more flexible for teams that want to mix
steps into their own jobs.

## 2. Deploy by digest, written to Git

**Decision:** the pipeline writes `image@sha256:...` into a Kustomize overlay.
Argo CD applies it. CI never holds cluster credentials.

**Why:** tags are mutable; digests are not, so the artifact that was scanned
and signed is the one that runs. Pull-based GitOps removes a high-value
credential from CI and gives a full audit trail of every deploy in Git
history. Rollback is `git revert`.

**Trade-off:** a deploy takes one Argo CD sync interval longer than a direct
`kubectl apply`, and there is a second repository path to keep tidy.

## 3. Scan before push

**Decision:** build the image locally, scan it, and push only if it passes.

**Why:** a vulnerable image that is pushed can be pulled, even if the pipeline
fails afterwards. Scanning first keeps the registry clean. The second build
is a cache hit, so it costs seconds.

**Trade-off:** multi-platform builds cannot be loaded locally; a
multi-arch variant would scan by digest after push to a staging repository
instead.

## 4. Fail only on fixable CRITICAL findings by default

**Decision:** gates use `ignore-unfixed` and fail on `CRITICAL`; everything
from `MEDIUM` up is still reported to the Security tab.

**Why:** a gate that fails on findings nobody can fix gets bypassed. Starting
strict on what is actionable keeps the gate trusted. Teams can tighten
`fail-on-severity` per service.

## 5. Keyless signing with an identity policy

**Decision:** cosign keyless signing through GitHub OIDC, verified in the
cluster by Kyverno against the shared workflow's identity.

**Why:** no signing keys to store or rotate. Because the certificate names
the reusable workflow, the policy expresses "built by the approved pipeline",
which is the property that matters, rather than "signed by some key".

**Trade-off:** verification depends on the public Sigstore infrastructure
(Fulcio, Rekor). An air-gapped setup would run a private Sigstore or use
KMS-backed keys.

## 6. Blue-green, not canary, for the sample

**Decision:** Argo Rollouts blue-green with pre-promotion analysis; manual
promotion in production.

**Why:** blue-green gives an instant, all-or-nothing switch and rollback,
with no traffic-splitting dependency (no service mesh or ingress
integration). Canary is the better fit for high-traffic services where a
small percentage of real traffic gives a meaningful signal; the
AnalysisTemplate can be reused with a Prometheus provider for that.

## 7. Optional gates skip instead of failing

**Decision:** Snyk and SonarQube run only when their tokens exist.

**Why:** teams can adopt the pipeline on day one and add commercial tools
later. Trivy always runs, so dependency scanning is never fully off.

## 8. Pin third-party actions to commit SHAs

**Decision:** every `uses:` points at a full SHA with the version in a
comment; Dependabot proposes updates.

**Why:** tags can be moved by whoever controls the action's repository. A
compromised tag in a shared template would reach every service at once.
