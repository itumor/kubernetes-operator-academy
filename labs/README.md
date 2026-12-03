# Real-world lab track (optional)
The browser does not compile Go or contact Kubernetes or AWS. Start with a disposable kind cluster, a compatible Go/Kubebuilder toolchain, and the scaffold in `webapp-operator/`. The snippets require integration with the generated project and have not been compiled here. Follow the [Kubebuilder quick start](https://book.kubebuilder.io/quick-start) for the current toolchain requirements; do not install into a production context.

## Five capstone briefs

| Project | API | Reconciliation goal | Failure and acceptance criteria |
|---|---|---|---|
| WebApp | WebApp.spec.replicas/image/port | Manage Deployment, Service, ConfigMap with stable keys and owner references | Reconcile twice; one child of each kind; delete child; recreate; delete parent; GC. Status tracks observed generation and real availability. |
| Database | Database.spec.engine/storage/backupPolicy | StatefulSet/PVC/Service and backup workflow; protect data with explicit deletion policy | Simulate storage failure, backup/restore and upgrades. Ensure cleanup never deletes retained data. |
| AWS | CloudDatabase.spec.instanceClass/region/deletionPolicy | Observe RDS/S3 by persisted external identity; asynchronous operations | Timeout after create must not duplicate; deletion waits for absence. Mock AWS client; no actual credentials or cloud spend. Compare Crossplane provider resources. |
| FinOps | OptimizationPolicy.spec.target/min/max/approval | Recommend or safely patch requests within bounds | Respect HPA/VPA and field ownership, dry-run, audit, rollback; never auto-evict production workloads in a lab. |
| Enterprise platform | Environment.spec.team/tier/region | Namespace/RBAC/NetworkPolicy/workload and external dependencies | Tenant isolation, ownership, cross-namespace limits, eventual readiness and safe deletion. Compare Crossplane Composition and KRO. |

For each project write an API contract and threat model; scaffold API/controller, generate CRDs/RBAC, add pure unit tests, envtest API tests and kind end-to-end tests, publish an image, deploy with generated Kustomize manifests or a Helm chart, and document upgrade/rollback and runbook. The four advanced briefs are design assignments, not complete deployable implementations.
