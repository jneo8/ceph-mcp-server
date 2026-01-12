# Ceph MCP Server Helm Chart

A Helm chart for deploying the Ceph MCP Server on Kubernetes.

## Overview

This chart deploys the Ceph MCP Server, which provides a Model Context Protocol interface for managing Ceph storage resources.

## Prerequisites

- Kubernetes 1.23+
- Helm 3.0+
- Access to a Ceph cluster with appropriate credentials
- Ceph monitor addresses accessible from the Kubernetes cluster

## Installation

### Quick Start (Development)

For development/testing with inline secrets (NOT recommended for production):

```bash
helm install my-mcp-server ./helm/ceph-mcp-server \
  --set ceph.monitors="mon1:6789,mon2:6789,mon3:6789" \
  --set ceph.clientId="admin" \
  --set ceph.defaultPool="rbd" \
  --set secrets.key="AQApH1tpul4oBxAAUhmSGzHOlG0bjB8qbaqI0A=="
```

### Production Installation (Recommended)

1. Get your Ceph authentication key:

```bash
sudo ceph auth get client.admin
```

Output will look like:
```
[client.admin]
    key = AQApH1tpul4oBxAAUhmSGzHOlG0bjB8qbaqI0A==
```

2. Create a secret with your Ceph key:

```bash
kubectl create secret generic ceph-credentials \
  --from-literal=key='AQApH1tpul4oBxAAUhmSGzHOlG0bjB8qbaqI0A=='
```

3. Create a values file (`my-values.yaml`):

```yaml
ceph:
  monitors: "mon1:6789,mon2:6789,mon3:6789"
  clientId: "admin"
  defaultPool: "rbd"

secrets:
  useExistingSecret: true
  existingSecretName: "ceph-credentials"

logging:
  level: "info"
  format: "json"

resources:
  limits:
    cpu: 500m
    memory: 256Mi
  requests:
    cpu: 100m
    memory: 128Mi
```

4. Install the chart:

```bash
helm install my-mcp-server ./helm/ceph-mcp-server \
  -f my-values.yaml
```

## Configuration

### Key Parameters

| Parameter | Description | Default |
|-----------|-------------|---------|
| `image.repository` | Docker image repository | `ghcr.io/jneo8/ceph-mcp-server` |
| `image.tag` | Docker image tag | `Chart.appVersion` |
| `image.pullPolicy` | Image pull policy | `IfNotPresent` |
| `replicaCount` | Number of replicas | `1` |
| `service.type` | Service type | `ClusterIP` |
| `service.port` | Service port | `8080` |
| `ceph.monitors` | Ceph monitor addresses (comma-separated) | `""` |
| `ceph.clientId` | Ceph client ID | `admin` |
| `ceph.defaultPool` | Default pool for RBD operations | `rbd` |
| `secrets.useExistingSecret` | Use existing secret | `false` |
| `secrets.existingSecretName` | Name of existing secret | `""` |
| `secrets.key` | Ceph authentication key (inline) | `""` |
| `logging.level` | Logging level (debug, info, warn, error) | `info` |
| `logging.format` | Logging format (json, text) | `json` |
| `resources.limits.cpu` | CPU limit | `500m` |
| `resources.limits.memory` | Memory limit | `256Mi` |
| `resources.requests.cpu` | CPU request | `100m` |
| `resources.requests.memory` | Memory request | `128Mi` |

## Accessing the MCP Server

The MCP server is deployed as a ClusterIP service (internal only). To access it:

### Port Forward

```bash
kubectl port-forward svc/my-mcp-server-ceph-mcp-server 8080:8080
```

Then connect to `http://localhost:8080`

### From Within the Cluster

Other pods can access the server at:

```
http://my-mcp-server-ceph-mcp-server.default.svc.cluster.local:8080
```

## Upgrading

```bash
helm upgrade my-mcp-server ./helm/ceph-mcp-server \
  -f my-values.yaml
```

## Uninstalling

```bash
helm uninstall my-mcp-server
```

## Troubleshooting

### Check Pod Status

```bash
kubectl get pods -l app.kubernetes.io/name=ceph-mcp-server
```

### View Logs

```bash
kubectl logs -l app.kubernetes.io/name=ceph-mcp-server -f
```

### Common Issues

1. **Connection refused to Ceph**: Verify `ceph.monitors` addresses are correct and accessible from the cluster
2. **Authentication failed**: Verify the Ceph key in the secret matches your cluster's client key
3. **Pool not found**: Ensure `ceph.defaultPool` exists in your Ceph cluster
4. **Pod not starting**: Check logs for detailed error messages

### Verify Ceph Connectivity

To test Ceph connectivity from within the pod:

```bash
kubectl exec -it <pod-name> -- sh
# Note: The distroless image doesn't have a shell, so this won't work
# Instead, check the logs for connection errors
```

## Security Notes

- The server runs as a non-root user (uid=65532)
- Root filesystem is read-only
- All Linux capabilities are dropped
- For production, always use `secrets.useExistingSecret` instead of inline keys
- Consider using a secret management solution like External Secrets Operator for sensitive data
- Ensure network policies restrict access to Ceph monitors appropriately

## Current Features

This MCP server currently supports:

- **Cluster Health** - Monitor cluster status
  - Get cluster health
- **Pool Management** - Storage pool operations
  - List pools
  - Get pool statistics
- **RBD (RADOS Block Device)** - Block storage management
  - List RBD images
  - Get image details

## Network Requirements

The Ceph MCP Server requires network access to:
- Ceph monitor nodes (default port 6789)
- Ceph OSD nodes (variable ports)

Ensure your Kubernetes network policies and firewall rules allow this connectivity.

## License

See the main project repository for license information.
