# Deployment Guide

## Production Deployment to Kubernetes

### Prerequisites

1. Kubernetes cluster with:
   - nginx-ingress-controller installed
   - cert-manager for TLS certificates
   - Storage class for PersistentVolumeClaim

2. Docker images built and pushed:
   ```bash
   ./build.sh
   ```

### Deploy to Production

1. Apply the production manifests:
   ```bash
   kubectl create namespace cow-count
   kubectl apply -k manifest/overlays/prod
   ```

2. Verify deployments:
   ```bash
   kubectl get all -n cow-count
   kubectl get ingress -n cow-count
   kubectl get pvc -n cow-count
   ```

3. Check TLS certificate status:
   ```bash
   kubectl get certificate -n cow-count
   kubectl describe certificate cow-count-tls -n cow-count
   ```

### Production URLs

- **Frontend**: https://cow-count.kalee-dc.click
- **Backend API**: https://api.cow-count.kalee-dc.click

### Environment Configuration

#### Frontend
The frontend is configured to use the backend API at:
```
REACT_APP_BACKEND_URL=http://api.cow-count.kalee-dc.click/api
```

This is set in `manifest/overlays/prod/frontend-env-patch.yaml`.

#### Backend
The backend runs on port 8081 and is exposed through Ingress at `api.cow-count.kalee-dc.click`.

### Data Persistence

The backend uses a StatefulSet with PersistentVolumeClaim:
- Volume size: 1Gi
- Mount path: `/app/data`
- Data file: `/app/data/cow_count.json`

### Scaling

Production is configured with 3 replicas each:
```yaml
replicas:
  - name: cow-count-backend
    count: 3
  - name: cow-count-frontend
    count: 3
```

### Troubleshooting

1. Check pod logs:
   ```bash
   kubectl logs -n cow-count -l app=cow-count-backend
   kubectl logs -n cow-count -l app=cow-count-frontend
   ```

2. Check Ingress status:
   ```bash
   kubectl describe ingress cow-count-ingress -n cow-count
   ```

3. Test backend directly:
   ```bash
   kubectl port-forward -n cow-count svc/cow-count-backend 8081:8081
   curl http://localhost:8081/api/count
   ```

4. Test API endpoint:
   ```bash
   curl http://api.cow-count.kalee-dc.click/api/count
   curl https://api.cow-count.kalee-dc.click/api/count
   ```

### Local Development

See individual README files:
- Backend: `backend/README.md`
- Frontend: `frontend/README.md`
