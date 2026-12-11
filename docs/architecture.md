# Architecture

## Kubernetes Operator Pattern

```
┌──────────────────────────────────────────────────────────────┐
│                    Kubernetes API Server                       │
│                                                                │
│   ┌─────────────────────┐    watches     ┌────────────────┐  │
│   │ Microservice CR     │◀──────────────│ Operator        │  │
│   │ (Custom Resource)   │               │ (Controller)    │  │
│   └─────────────────────┘               └───────┬─────────┘  │
│                                                  │ creates/   │
│                                                  │ updates    │
│   ┌──────────┐ ┌─────────┐ ┌─────┐ ┌────────┐  │            │
│   │Deployment│ │ Service │ │ HPA │ │Ingress │◀─┘            │
│   └──────────┘ └─────────┘ └─────┘ └────────┘               │
└──────────────────────────────────────────────────────────────┘
```

## Reconciliation Loop

```
Watch Microservice CR
        │
        ▼
  CR changed? ───No──→ Sleep (wait for event)
        │ Yes
        ▼
  Add finalizer
        │
        ▼
  Create/Update Deployment
  (image, replicas, resources, probes)
        │
        ▼
  Create/Update Service
  (port mapping)
        │
        ▼
  Autoscaling enabled? ───Yes──→ Create/Update HPA
        │ No
        ▼
  Ingress configured? ───Yes──→ Create/Update Ingress
        │ No
        ▼
  Read Deployment status
        │
        ▼
  Update CR status
  (readyReplicas, phase, managedResources)
```

## CRD: Microservice

```yaml
apiVersion: platform.taskflow.dev/v1alpha1
kind: Microservice
spec:
  image: "..."        # Required: container image
  port: 5000          # Service port
  replicas: 3         # Desired replicas (1-20)
  resources: {...}    # CPU/memory requests+limits
  autoscaling: {...}  # Optional: HPA config
  health: {...}       # Liveness/readiness config
  monitoring: true    # Prometheus annotations
  ingress: {...}      # Optional: external access
status:
  phase: Running      # Pending|Deploying|Running|Degraded|Failed
  readyReplicas: 3
  managedResources: [Deployment, Service, HPA, Ingress]
```

## What the Operator Creates

| Input | Kubernetes Resource | Details |
|-------|-------------------|---------|
| `spec.image` + `spec.replicas` | Deployment | With resource limits, probes |
| `spec.port` | Service | ClusterIP, port 80 → container port |
| `spec.autoscaling` | HPA | CPU-based scaling |
| `spec.ingress` | Ingress | Host-based routing |
| `spec.monitoring: true` | Pod annotations | `prometheus.io/scrape: true` |

## Trade-offs

| Decision | Why | Alternative |
|----------|-----|-------------|
| Kubebuilder over Operator SDK | Standard Go, less abstraction | Operator SDK — adds Ansible/Helm options |
| CRD over Helm | Declarative, reconciliation loop | Helm — imperative, no self-healing |
| Owner references | Auto-cleanup when CR deleted | Manual cleanup — error-prone |
| Finalizer pattern | Clean shutdown of resources | No finalizer — orphaned resources |
| v1alpha1 | Signals API is evolving | v1 — locks API surface too early |
