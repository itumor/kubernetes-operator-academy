# Kubernetes Operator Academy — Visual Asset Catalog

A complete starter asset pack: 30 numbered groups, plus individual transparent sprites, source artwork, machine-readable metadata and an offline preview.

## Usage and design decisions

- Environments: 1920 × 1080 WebP backgrounds, cropped and upscaled from a generated six-panel image. The original composite is included under `source/`. They are decorative and not literal cluster diagrams.
- Technical diagrams: editable SVG plus 1600 × 900 PNG. They are conceptual snapshots, not a live simulation. Overlay dynamic values and state, or render live nodes and connectors directly in SVG.
- Sprite sheets: transparent PNG/SVG with JSON frame metadata, 256 × 256 cells, plus separate 512 × 512 PNG/SVG files. Seven 256 × 256 achievement PNGs are also included.
- Technology badges are original text-based icons, not official trademarks or project logos. Cloud sprites are generic, not official AWS icons.
- Generated and vector artwork were prepared specifically for this pack. Verify third-party trademark guidelines before substituting official project marks.
- For accessibility, label every interactive resource and use shape, icon and text in addition to color. Respect reduced-motion preferences.

## Palette

| Role | Hex |
|---|---|
| blue | `#60a5fa` |
| cyan | `#22d3ee` |
| purple | `#a78bfa` |
| green | `#4ade80` |
| amber | `#fbbf24` |
| red | `#fb7185` |
| gray | `#94a3b8` |
| white | `#e5edf9` |

## Asset inventory

### 01-reconciliation-loop

Control-loop flow from spec to observation, comparison and action.

**Size:** 1600 × 900  
**Files:** `diagrams/01-reconciliation-loop.svg`, `diagrams/01-reconciliation-loop.png`  
**Game integration:** Animate the connectors; keep desired and observed values in HTML overlays.

### 02-operator-architecture

Operator, API server, storage and native workload controllers.

**Size:** 1600 × 900  
**Files:** `diagrams/02-operator-architecture.svg`, `diagrams/02-operator-architecture.png`  
**Game integration:** Use as an architectural overview; arrows simplify API-mediated interactions.

### 03-crd-versus-cr

Distinguishes API definition from resource instances.

**Size:** 1600 × 900  
**Files:** `diagrams/03-crd-versus-cr.svg`, `diagrams/03-crd-versus-cr.png`  
**Game integration:** Use editable YAML beside the diagram.

### 04-controller-internals

Simplified informer, cache, event handler, queue and reconciler architecture.

**Size:** 1600 × 900  
**Files:** `diagrams/04-controller-internals.svg`, `diagrams/04-controller-internals.png`  
**Game integration:** Step through each stage with a moving marker; model cache lag.

### 05-drift-self-healing

A deleted Pod is restored by the native workload controller.

**Size:** 1600 × 900  
**Files:** `diagrams/05-drift-self-healing.svg`, `diagrams/05-drift-self-healing.png`  
**Game integration:** Use live pod sprites and a separate Deployment-deletion challenge.

### 06-finalizer-lifecycle

Deletion timestamp, cleanup, finalizer removal and final deletion.

**Size:** 1600 × 900  
**Files:** `diagrams/06-finalizer-lifecycle.svg`, `diagrams/06-finalizer-lifecycle.png`  
**Game integration:** Animate retry branch; keep failure status visible.

### 07-ownership-garbage-collection

Kubernetes owner hierarchy, not an external-resource ownership model.

**Size:** 1600 × 900  
**Files:** `diagrams/07-ownership-garbage-collection.svg`, `diagrams/07-ownership-garbage-collection.png`  
**Game integration:** Toggle owner deletion and propagation policies.

### 08-workqueue-retries

Queue success and failure branches with retry backoff.

**Size:** 1600 × 900  
**Files:** `diagrams/08-workqueue-retries.svg`, `diagrams/08-workqueue-retries.png`  
**Game integration:** Animate a countdown, queue depth and retry counter.

### 09-spec-status-conditions

Custom Resource spec, status and conditions.

**Size:** 1600 × 900  
**Files:** `diagrams/09-spec-status-conditions.svg`, `diagrams/09-spec-status-conditions.png`  
**Game integration:** Let the learner inspect stale observedGeneration and condition transitions.

### 10-admission-webhooks

Conceptual admission request path with rejection and persistence.

**Size:** 1600 × 900  
**Files:** `diagrams/10-admission-webhooks.svg`, `diagrams/10-admission-webhooks.png`  
**Game integration:** Inject invalid YAML or a rejected admission response.

### 11-kubernetes-hq

Kubernetes command headquarters

**Size:** 1920 × 1080  
**Files:** `environments/11-kubernetes-hq.webp`  
**Game integration:** Main menu, overview and campaign hub. Cropped and upscaled from generated composite; add contrast overlay for text.

### 12-operator-development-lab

Operator development lab

**Size:** 1920 × 1080  
**Files:** `environments/12-operator-development-lab.webp`  
**Game integration:** Coding and API design missions. Cropped and upscaled from generated composite; add contrast overlay for text.

### 13-virtual-kubernetes-cluster

Virtual cluster

**Size:** 1920 × 1080  
**Files:** `environments/13-virtual-kubernetes-cluster.webp`  
**Game integration:** Interactive resource simulator backdrop. Cropped and upscaled from generated composite; add contrast overlay for text.

### 14-incident-command-center

Incident command center

**Size:** 1920 × 1080  
**Files:** `environments/14-incident-command-center.webp`  
**Game integration:** Troubleshooting and failure missions. Cropped and upscaled from generated composite; add contrast overlay for text.

### 15-cloud-infrastructure-zone

Cloud infrastructure zone

**Size:** 1920 × 1080  
**Files:** `environments/15-cloud-infrastructure-zone.webp`  
**Game integration:** Simulated external infrastructure missions. Cropped and upscaled from generated composite; add contrast overlay for text.

### 16-architecture-workshop

Architecture workshop

**Size:** 1920 × 1080  
**Files:** `environments/16-architecture-workshop.webp`  
**Game integration:** Technology selection and design challenges. Cropped and upscaled from generated composite; add contrast overlay for text.

### 17-kubernetes-resource-sprites

Eight transparent Kubernetes resource sprites.

**Size:** 1024 × 512  
**Files:** `sprites/17-kubernetes-resource-sprites.svg`, `sprites/17-kubernetes-resource-sprites.png`, `sprites/17-kubernetes-resource-sprites.json`  
**Game integration:** Use frame metadata for CSS background positions or use individual files. Individual 512 × 512 SVG/PNG frames are also in sprites/individual/.

### 18-operator-robot

Friendly robotic Operator companion.

**Size:** 512 × 512  
**Files:** `sprites/18-operator-robot.svg`, `sprites/18-operator-robot.png`  
**Game integration:** Place next to hints and lesson feedback.

### 19-api-server

API server asset.

**Size:** 512 × 512  
**Files:** `sprites/19-api-server.svg`, `sprites/19-api-server.png`  
**Game integration:** Place at the center of the simulation graph.

### 20-controller-component-sprites

Controller internals sprites.

**Size:** 1024 × 512  
**Files:** `sprites/20-controller-component-sprites.svg`, `sprites/20-controller-component-sprites.png`, `sprites/20-controller-component-sprites.json`  
**Game integration:** Animate event flow using SVG or DOM overlays. Individual 512 × 512 SVG/PNG frames are also in sprites/individual/.

### 21-cloud-resource-sprites

Generic cloud infrastructure resource sprites, not official AWS icons.

**Size:** 1024 × 512  
**Files:** `sprites/21-cloud-resource-sprites.svg`, `sprites/21-cloud-resource-sprites.png`, `sprites/21-cloud-resource-sprites.json`  
**Game integration:** Use in simulated cloud-resource missions. Individual 512 × 512 SVG/PNG frames are also in sprites/individual/.

### 22-resource-health-states

Four health state icons.

**Size:** 1024 × 256  
**Files:** `sprites/22-resource-health-states.svg`, `sprites/22-resource-health-states.png`, `sprites/22-resource-health-states.json`  
**Game integration:** Pair icons with text labels and ARIA descriptions; do not rely on color alone. Individual 512 × 512 SVG/PNG frames are also in sprites/individual/.

### 23-achievement-badges

Seven achievement badges, 256 × 256 cells.

**Size:** 1024 × 512  
**Files:** `sprites/23-achievement-badges.svg`, `sprites/23-achievement-badges.png`, `sprites/23-achievement-badges.json`  
**Game integration:** Unlock based on actual learning performance. Individual 512 × 512 SVG/PNG frames are also in sprites/individual/.

### 24-academy-map

Twelve-zone learning campaign map.

**Size:** 1600 × 900  
**Files:** `diagrams/24-academy-map.svg`, `diagrams/24-academy-map.png`, `diagrams/24-academy-map.json`  
**Game integration:** Overlay clickable buttons and dynamic mastery states; use positions from the JSON file.

### 25-kubebuilder

Original Kubebuilder technology badge (not official logo).

**Size:** 512 × 512  
**Files:** `badges/25-kubebuilder.svg`, `badges/25-kubebuilder.png`  
**Game integration:** Use in framework selection; link to official project documentation.

### 26-operator-sdk

Original Operator SDK technology badge (not official logo).

**Size:** 512 × 512  
**Files:** `badges/26-operator-sdk.svg`, `badges/26-operator-sdk.png`  
**Game integration:** Use in framework selection; link to official project documentation.

### 27-go

Original Go technology badge (not official logo).

**Size:** 512 × 512  
**Files:** `badges/27-go.svg`, `badges/27-go.png`  
**Game integration:** Use in framework selection; link to official project documentation.

### 28-crossplane

Original Crossplane technology badge (not official logo).

**Size:** 512 × 512  
**Files:** `badges/28-crossplane.svg`, `badges/28-crossplane.png`  
**Game integration:** Use in framework selection; link to official project documentation.

### 29-kopf

Original Python / KOPF technology badge (not official logo).

**Size:** 512 × 512  
**Files:** `badges/29-kopf.svg`, `badges/29-kopf.png`  
**Game integration:** Use in framework selection; link to official project documentation.

### 30-kube-rs

Original Rust / kube-rs technology badge (not official logo).

**Size:** 512 × 512  
**Files:** `badges/30-kube-rs.svg`, `badges/30-kube-rs.png`  
**Game integration:** Use in framework selection; link to official project documentation.

## Integration example

```html
<img src="environments/11-kubernetes-hq.webp" alt="" class="scene">
<img src="sprites/individual/pod.svg" alt="Pod: healthy">
<img src="diagrams/04-controller-internals.svg" alt="Controller architecture">
```

For live diagrams, use the SVG as a reference and build nodes/edges in your DOM with changing state. Avoid covering fixed SVG labels with live values. Use `manifest.json` to populate an asset browser. Open `index.html` directly for an offline gallery.

## Technical references

- [Kubernetes Operator pattern](https://kubernetes.io/docs/concepts/extend-kubernetes/operator/)
- [Kubernetes controllers](https://kubernetes.io/docs/concepts/architecture/controller/)
- [Custom resources](https://kubernetes.io/docs/concepts/extend-kubernetes/api-extension/custom-resources/)
- [Finalizers](https://kubernetes.io/docs/concepts/overview/working-with-objects/finalizers/)
- [Owners and dependents](https://kubernetes.io/docs/concepts/overview/working-with-objects/owners-dependents/)
- [Admission controllers](https://kubernetes.io/docs/reference/access-authn-authz/admission-controllers/)
- [Kubebuilder Book](https://book.kubebuilder.io/)
- [controller-runtime](https://github.com/kubernetes-sigs/controller-runtime)
- [client-go](https://github.com/kubernetes/client-go)
- [Operator SDK](https://sdk.operatorframework.io/)
- [KOPF](https://docs.kopf.dev/)
- [kube-rs](https://kube.rs/)
- [Crossplane](https://docs.crossplane.io/)

The diagrams use conceptual interpretations of these references. Exact implementation and API behavior should be checked when building real labs.
