# Symphony Operator Template

This project is a template for a Kubernetes operator in Go that can deploy multiple applications using a custom resource called `ApplicationSet`.

## Features
- Define multiple applications in a single CRD
- Deploy each application as a Kubernetes Deployment (extendable)
- Example Dockerfiles for both operator and sample app

## Quick Start

### 1. Build the Operator Docker Image
```
make docker-build
```

### 2. Build the Sample App Docker Image
```
cd app-sample
docker build -t sample-app:latest .
```

### 3. Deploy the Operator to Kubernetes
```
make deploy
```

### 4. Create an ApplicationSet Custom Resource
Edit and apply a manifest like:
```yaml
apiVersion: apps.example.com/v1alpha1
kind: ApplicationSet
metadata:
  name: my-app-set
spec:
  applications:
    - name: sample-app
      image: sample-app:latest
      replicas: 2
      env:
        GREETING: "Hello"
```

## Extending
- Add logic in `internal/controller/applicationset_controller.go` to create Deployments, Services, etc.
- Add more sample apps in their own folders with Dockerfiles.

## References
- [Kubebuilder Book](https://book.kubebuilder.io/)
- [Kubernetes Operator Pattern](https://kubernetes.io/docs/concepts/extend-kubernetes/operator/)

