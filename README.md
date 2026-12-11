# Custom Kubernetes Operator — Microservice Controller

A Kubernetes operator written in Go using Kubebuilder that manages the full lifecycle of microservices through a custom `Microservice` CRD. One YAML deploys a complete service: Deployment, Service, HPA, Ingress, Prometheus annotations, and health checks — all reconciled automatically.

## What This Demonstrates

- **Deep Kubernetes knowledge** — CRDs, controllers, reconciliation loops
- **Go programming** — Production Go with controller-runtime
- **Operator pattern** — Self-healing infrastructure beyond static YAML
- **API design** — Versioned CRD with validation, defaults, status subresource

## How It Works

```
kubectl apply -f microservice.yaml
        │
        ▼
  Operator watches for Microservice CRs
        │
        ▼
  Creates: Deployment + Service + HPA + Ingress
        │
        ▼
  Continuously reconciles desired state
  (self-healing, auto-scaling, status updates)
```

## Example

```yaml
apiVersion: platform.taskflow.dev/v1alpha1
kind: Microservice
metadata:
  name: taskflow-backend
spec:
  image: ghcr.io/sheraz-amjad/taskflow-backend:latest
  port: 5000
  replicas: 3
  autoscaling:
    maxReplicas: 10
    targetCPU: 70
  ingress:
    host: taskflow.example.com
```

This single CR creates a Deployment (3 replicas, health checks, resource limits), Service, HPA (scale to 10 at 70% CPU), and Ingress — all with owner references for automatic cleanup.

## Project Structure

```
├── api/v1alpha1/
│   ├── microservice_types.go       # CRD type definitions
│   ├── groupversion_info.go        # API group registration
│   └── zz_generated.deepcopy.go    # Generated DeepCopy methods
├── internal/controller/
│   └── microservice_controller.go  # Reconciliation logic
├── cmd/
│   └── main.go                     # Operator entry point
├── config/
│   ├── crd/bases/                  # Generated CRD YAML
│   ├── manager/manager.yaml        # Operator Deployment
│   └── samples/                    # Example Microservice CRs
├── Dockerfile                      # Multi-stage (distroless)
├── go.mod
└── .github/workflows/
    └── operator-ci.yml             # Test, lint, build, validate
```

## Quick Start

```bash
# Install the CRD
kubectl apply -f config/crd/bases/

# Deploy the operator
kubectl apply -f config/manager/

# Create a microservice
kubectl apply -f config/samples/microservice_basic.yaml

# Watch it work
kubectl get microservices -w
# NAME               IMAGE                                           REPLICAS   READY   PHASE
# taskflow-backend   ghcr.io/sheraz-amjad/taskflow-backend:latest   3          3       Running
```

## CRD Spec

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `image` | string | required | Container image |
| `port` | int32 | 5000 | Container port |
| `replicas` | int32 | 3 | Desired replicas (1-20) |
| `resources` | object | 100m/500m CPU, 128Mi/512Mi mem | Resource requests/limits |
| `autoscaling` | object | nil | HPA config (maxReplicas, targetCPU) |
| `health.path` | string | /api/health | Probe endpoint |
| `monitoring` | bool | true | Add Prometheus scrape annotations |
| `ingress` | object | nil | Host-based Ingress |

## Status

```bash
kubectl get ms taskflow-backend -o yaml
```

```yaml
status:
  phase: Running
  readyReplicas: 3
  availableReplicas: 3
  managedResources:
    - Deployment
    - Service
    - HPA
    - Ingress
```

## License

MIT
