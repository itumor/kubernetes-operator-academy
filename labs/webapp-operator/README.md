# WebApp operator scaffold lab

Official references: https://book.kubebuilder.io/quick-start, https://book.kubebuilder.io/cronjob-tutorial/controller-implementation, https://book.kubebuilder.io/reference/envtest.

1. Install compatible Go, Kubebuilder, kubectl, Docker and kind following official requirements.
2. Create and select a disposable cluster: `kind create cluster --name operator-academy`; `kubectl config use-context kind-operator-academy`; verify `kubectl config current-context`.
3. In a new empty directory:

```sh
kubebuilder init --domain academy.example --repo example.com/academy
kubebuilder create api --group platform --version v1alpha1 --kind WebApp
```

4. Merge the `WebAppSpec` and `WebAppStatus` definitions from `types.go` into the generated API file; retain the generated resource/list definitions and scheme registration. Add `// +kubebuilder:subresource:status` to the generated WebApp type. Replace the scaffold reconciler body/setup using `controller.go` (retain appropriate generated imports and reconcile struct). The example manages the Deployment; add Service/ConfigMap as exercises.
5. `make generate manifests`; inspect the generated CRD and RBAC, then `make install`; `make run`. In another shell `kubectl apply -f /path/to/sample.yaml` and inspect the WebApp and Deployment.
6. Test repeated reconcile, delete Deployment, modify replicas, and observe Ready/status. Add envtest for invalid CR admission and update conflicts. Use kind for readiness, actual Pods and garbage collection. `make test` executes project tests after they are authored.
7. Optional container: `make docker-build IMG=academy/webapp:v0.1.0`, `kind load docker-image academy/webapp:v0.1.0 --name operator-academy`, `make deploy IMG=academy/webapp:v0.1.0`. Stop local `make run` first. Review image pull policy and context. Clean up with `kind delete cluster --name operator-academy` when done.

This lab is a scaffold integration exercise, not a fully built project. Generated files depend on the installed Kubebuilder version. The supplied Go fragments are uncompiled here. Pin dependencies in the scaffold go.mod; never reuse production credentials. Helm packaging is optional: keep CRD upgrades explicitly managed, grant only generated scoped RBAC, set resource limits/probes, and avoid uninstalling CRDs with live CRs.
