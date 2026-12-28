# Step 5 — Platform & infrastructure (`infra/`)

NusaClear ships production-style manifests and automation for **Kubernetes (Kustomize)**, **Terraform**, and **Ansible**.

## 1. Kubernetes (`infra/k8s/`)

- **`base/`:** Namespace (`nusaclear`), ConfigMap, Secret template (`secret.example.yaml`), PostgreSQL 17 StatefulSet + PVC, deployments for **Ada**, **Rail**, **Bima**, and **Next.js Dashboard**, daily EOD **`CronJob`** (`banking:reconcile --json`), and zero-trust **NetworkPolicies** restricting DB/rail/Bima ingress.
  - All app pods run as non-root (`65532` / `1001`) with `readOnlyRootFilesystem: true`, `allowPrivilegeEscalation: false`, and `drop: ["ALL"]`.
  - API deployments use `banking:setup` as an **`initContainer`** so schema migrations and idempotent seeders complete before serving traffic.
- **`overlays/local/`:** Maps images to `localhost/*:local` with `imagePullPolicy: IfNotPresent` for `kind`/`k3s`.
- **`overlays/production/`:** Scales API and worker replicas to 2 and adds `PodDisruptionBudget` resources.

Deploy locally on `kind`/`k3s`:

```sh
# 1. Create namespace & secret (or provision via Terraform below)
kubectl apply -f infra/k8s/base/namespace.yaml
kubectl apply -f my-local-secret.yaml   # copied from secret.example.yaml

# 2. Deploy manifests
kubectl apply -k infra/k8s/overlays/local
kubectl -n nusaclear get pods
```

## 2. Terraform (`infra/terraform/`)

Provisions the namespace, runtime `ConfigMap`, and randomly generated Kubernetes `Secret` (`APP_KEY`, `RAIL_TOKEN`, `OPERATOR_TOKEN`, `POSTGRES_PASSWORD`) without hardcoding secrets in Git.

```sh
cd infra/terraform
cp terraform.tfvars.example terraform.tfvars
terraform init
terraform plan
terraform apply
```

> Note: before production use, replace the dev DB URLs in `main.tf` with your managed PostgreSQL instance or external secret manager (e.g., AWS RDS + External Secrets Operator) and remote encrypted Terraform state backend.

## 3. Ansible (`infra/ansible/`)

Bootstraps and hardens Linux host nodes before deploying container/Kubernetes workloads:

- Baseline security packages (`fail2ban`, `ufw`, `unattended-upgrades`)
- Non-root `nusaclear` user
- SSH hardening (disables root login, password auth, X11 forwarding)
- Default-deny UFW firewall allowing only ports `22`, `80`, `443`
- Kernel sysctl tuning (`rp_filter`, `tcp_syncookies`, `accept_redirects=0`, `swappiness=10`)

```sh
cd infra/ansible
cp inventory.example.ini inventory.ini
ansible-playbook -i inventory.ini site.yml --check   # dry-run first
ansible-playbook -i inventory.ini site.yml
```
