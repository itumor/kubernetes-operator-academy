# Kubernetes Operator Academy — From Zero to Architect

A fully local browser-based **core training application**, built with HTML, CSS, vanilla ES modules, stateful JavaScript and an SVG control-plane graph. No backend, network API, account or npm install required.

## Repository edition

This public repository contains the playable browser distribution with all 130 runtime images split into 20 local asset packs. The modular ES source and the 22 engine/campaign tests are available in `source/`. The [optional Go scaffold lab](labs/README.md) is available. The [original design asset catalog](academy-assets/ASSET_CATALOG.md) and its complete generated asset kit are included. The [original self-contained HTML](https://itumor.github.io/kubernetes-operator-academy/standalone.html) and the [ten supplemental WebP images](academy-assets/bonus/) are included. The supplemental images are owner-confirmed ChatGPT-generated artwork. No license has been selected.

## Live demo

[Open Kubernetes Operator Academy on GitHub Pages](https://itumor.github.io/kubernetes-operator-academy/)

![Kubernetes Operator Academy, showing the control-loop lesson and simulator](docs/screenshots/academy-dashboard.png)

## Launch
- **Easiest:** download and extract this repository, then open `index.html` in Chrome. All game resources are local.
- Alternatively run `python3 -m http.server 8080` and open `http://localhost:8080`.
- Run `cd source && npm test` for 22 deterministic Node.js tests. All 22 passed locally on the public repository edition. A separate workflow runs the Node tests and builds the standalone artifact on GitHub Actions.
- `python3 build.py` regenerates a standalone HTML file from the runtime packs and extracts the images. It overwrites `standalone.html` in the working directory; use a disposable checkout if you need to preserve the original file.
- The deployed Pages build passed a Chrome smoke test: apply five desired replicas, reconcile until five are ready, and open the campaign map. Safari and local-file persistence remain unverified.

## Training flow
Start with mission 1. Apply spec replicas=5. Click Next event to inspect the API/watch/cache/queue/reconciler stages, or Play for automatic progression. Delete a Pod and watch the native workload controller replace it. Pass the knowledge check below the simulator and Verify mission. Use the campaign map to move between all 12 missions. The simulator is shared with the coding and incident workflows; returning via the Academy tab preserves the current experiment, while choosing a roadmap mission resets it.

The five modes include 12 lessons with objective predicates, an unrestricted simulation sandbox, 10 editable code exercises with structural checks and downloads, 30 evidence-driven incident cases and 6 architecture cases. Progress awards require simulation objectives and correct quiz answers (where applicable). Incidents require investigation; some also seed a live failure. XP and badges are local practice indicators, not certification or proof of production expertise.

## Design library
The original visual library contains 30 numbered groups, six environments, conceptual diagrams, sprites, and achievement badges. The 130 runtime images are included in `assets/pack-*.js`. Run the build script to extract them under `academy-assets/`.

## Simulation fidelity and remaining scope
- A single Database key, namespace, deployment and optional external RDS identity are modeled. This is intentionally not an actual Kubernetes API server, distributed queue or controller-runtime implementation. Cache lag, retries, RBAC, admission, status, optimistic conflict injection, external async cleanup and garbage collection are simplified. Native Deployment/ReplicaSet behavior is represented by a simplified pod controller, not a complete owner-reference graph. Delay is in simulation ticks; no production timing claims. API migration is a guided state transition, not webhook conversion or storage migration implementation.
- Incident evidence is authored snapshots; selected cases seed engine faults rather than reproduce entire real-world incidents. Architecture cases accept two defensible answers; they are not a full quantitative technology evaluation. Coding checks validate expected tokens, not Go semantics; showing solutions is allowed and practice scores can be improved by retrying. The terminal supports a documented shorthand, not arbitrary kubectl or YAML parsing.
- The 10 code exercises are snippets. The WebApp scaffold lab and five capstone briefs are optional; five complete deployable projects, Go compilation, real cloud provisioning, full multi-resource/multi-worker load simulation, a full final assessment, retention/streak analytics, and semantic code grading remain outside this release.
- No real credentials or billable resources are accessed.

## Primary technical references
- [Kubernetes controllers](https://kubernetes.io/docs/concepts/architecture/controller/) and [Operator pattern](https://kubernetes.io/docs/concepts/extend-kubernetes/operator/)
- [Custom resources](https://kubernetes.io/docs/concepts/extend-kubernetes/api-extension/custom-resources/), [API concepts](https://kubernetes.io/docs/reference/using-api/api-concepts/), [finalizers](https://kubernetes.io/docs/concepts/overview/working-with-objects/finalizers/), [owners/dependents](https://kubernetes.io/docs/concepts/overview/working-with-objects/owners-dependents/)
- [controller-runtime reconcile](https://pkg.go.dev/sigs.k8s.io/controller-runtime/pkg/reconcile), [client-go](https://github.com/kubernetes/client-go), [Kubebuilder quick start](https://book.kubebuilder.io/quick-start), [envtest](https://book.kubebuilder.io/reference/envtest)
- [Crossplane](https://docs.crossplane.io/), [KRO](https://kro.run/), [Operator SDK](https://sdk.operatorframework.io/), [KOPF](https://docs.kopf.dev/), [kube-rs](https://kube.rs/), [Java Operator SDK](https://javaoperatorsdk.io/)