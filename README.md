# Symphony Operator Template

This project is a template for a Kubernetes operator in Go that deploys ERPNext using a custom resource called `SymphonyErp`.

## Features
- Manage ERPNext deployment via a single CRD
- Deploy ERPNext as a Kubernetes Deployment and Service (no Helm required)
- Example manifest for SymphonyErp

## Quick Start

### 1. Build the Operator Docker Image
```
make docker-build
```

### 2. Deploy the Operator to Kubernetes
```
make deploy
```

### 3. Create a SymphonyErp Custom Resource
Apply a manifest like:
```yaml
apiVersion: apps.example.com/v1alpha1
kind: SymphonyErp
metadata:
  name: my-erp
spec:
  siteName: "erp.mydomain.com"
  dbHost: "mariadb"
  dbPort: "3306"
  dbRootUser: "root"
  dbRootPassword: "password"
  adminPassword: "admin"
  erpNextVersion: "14.0.0"
```

## Extending
- Add logic in `internal/controller/symphonyerp_controller.go` to customize ERPNext deployment.

## References
- [Kubebuilder Book](https://book.kubebuilder.io/)
- [Kubernetes Operator Pattern](https://kubernetes.io/docs/concepts/extend-kubernetes/operator/)
