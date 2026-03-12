## gitops-deployment-generator

**gitops-deployment-generator** is a CLI tool that connects to a GitHub repository, detects the application stack, and generates a GitOps-ready deployment repository for ArgoCD, including:

- **Dockerfile**
- **Helm chart**
- **Kubernetes manifests (via Helm templates)**
- **ArgoCD `Application` manifest**

The generated output follows GitOps best practices and is ready to be committed to a GitOps repository and deployed via ArgoCD.

### Architecture

- **Language**: Go (Golang)
- **CLI**: `cobra`
- **Git & GitHub**:
  - Uses the **GitHub REST API** to fetch repository metadata (clone URL, default branch).
  - Uses `git clone` under the hood to fetch source code.
- **Detection**:
  - Scans the cloned repository for stack-specific files.
- **Generation**:
  - Renders **Dockerfiles** and **ArgoCD manifests** from Go templates.
  - Copies and parameterises **Helm charts** from embedded templates.

Key packages:

- `cmd/`: Cobra CLI commands (`generate`, `detect`, `helm`, `dockerfile`).
- `internal/detector/`: Application stack detection.
- `internal/generator/`: Dockerfile, Helm chart, ArgoCD manifest generation.
- `internal/git/`: GitHub metadata fetching and repository cloning.
- `pkg/templates/`: Embedded templates backed by files in `templates/`.

### Installation

```bash
go install github.com/ajeet/gitops-deployment-generator@latest
```

Or build from source:

```bash
git clone https://github.com/your-org/gitops-deployment-generator.git
cd gitops-deployment-generator
go build ./...
```

### CLI Usage

#### Generate a full GitOps repository

```bash
gitops-gen generate \
  --repo https://github.com/user/node-app \
  --output ./deploy
```

Resulting structure:

```text
deploy/node-app/
  Dockerfile
  helm/
  argocd/
  README.md
```

#### Detect application type only

```bash
gitops-gen detect \
  --repo https://github.com/user/app
```

Output (one of):

- `node`
- `python`
- `java`

#### Generate only a Helm chart

```bash
gitops-gen helm \
  --type node \
  --name sample-app \
  --image-repo ghcr.io/user/sample-app \
  --image-tag v1.0.0 \
  --output ./output
```

This will create:

```text
output/helm/
  Chart.yaml
  values.yaml
  templates/
    deployment.yaml
    service.yaml
    ingress.yaml
    hpa.yaml
```

#### Generate only a Dockerfile

```bash
gitops-gen dockerfile \
  --type python \
  --output ./output
```

Creates:

```text
output/Dockerfile
```

### Application Detection

Detection is file-based:

- **Node.js**
  - Detects if `package.json` exists.
- **Python**
  - Detects if `requirements.txt` or `pyproject.toml` exists.
- **Java**
  - Detects if `pom.xml` or `build.gradle` exists.

Implementation lives in `internal/detector/`:

- `detector.go`: Orchestrates detection and exposes `DetectApplicationType`.
- `node.go`, `python.go`, `java.go`: Stack-specific heuristics.

### Generated Dockerfiles

Optimised base images and simple entrypoints per stack:

- **Node.js**
  - Base image: `node:18-alpine`
  - Installs dependencies with `npm ci --only=production`
  - Exposes port `3000`
  - Entrypoint: `npm start`
- **Python**
  - Base image: `python:3.11-slim`
  - Installs from `requirements.txt`
  - Exposes port `8000`
  - Entrypoint: `python app.py`
- **Java**
  - Multi-stage Maven build (`maven:3.9.6-eclipse-temurin-17`)
  - Runtime base: `eclipse-temurin:17-jre-alpine`
  - Copies built JAR and runs `java -jar app.jar`

Templates live under `templates/dockerfiles/` and are rendered by `internal/generator/dockerfile.go`.

### Generated Helm Charts

Structure:

```text
helm/
  Chart.yaml
  values.yaml
  templates/
    deployment.yaml
    service.yaml
    ingress.yaml
    hpa.yaml
```

Key `values.yaml` fields:

- **image.repository**
- **image.tag**
- **service.port**
- **replicaCount**
- **resources** (requests and limits)
- **ingress** configuration
- **autoscaling** configuration
- **env** list for environment variables

Best practices included:

- **Labels**:
  - `app.kubernetes.io/name`
  - `app.kubernetes.io/instance`
  - `app.kubernetes.io/managed-by`
- **Probes**:
  - HTTP **liveness** and **readiness** probes on `/` and the `http` port.
- **Resources**:
  - Configurable usage via `values.yaml` (`requests` and `limits`).
- **Autoscaling**:
  - Optional `HorizontalPodAutoscaler` using CPU utilization.

Implementation:

- `templates/helm/Chart.yaml.tmpl` and `templates/helm/values.yaml.tmpl` are rendered by `internal/generator/helm.go`.
- Raw Helm templates in `templates/helm/templates/` are copied into the generated chart.

### ArgoCD Application Generation

The ArgoCD manifest is generated to:

```text
argocd/application.yaml
```

Example template:

```yaml
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: sample-app
  namespace: argocd
spec:
  project: default
  source:
    repoURL: REPLACE_WITH_GITOPS_REPO_URL
    targetRevision: main
    path: helm
  destination:
    server: https://kubernetes.default.svc
    namespace: default
  syncPolicy:
    automated:
      prune: true
      selfHeal: true
    syncOptions:
      - CreateNamespace=true
```

When running `gitops-gen generate`, the tool:

1. Uses the GitHub API to discover the **default branch**.
2. Sets `.spec.source.targetRevision` to that branch.
3. Points `.spec.source.path` to `helm`.
4. Sets `.spec.source.repoURL` to a placeholder `REPLACE_WITH_GITOPS_REPO_URL` which you should replace with the URL of your GitOps repository containing the generated configuration.

Generation logic is in `internal/generator/argocd.go` and the template is at `templates/argocd/application.yaml.tmpl`.

### Example Workflow with ArgoCD

1. Generate GitOps deployment:

   ```bash
   gitops-gen generate \
     --repo https://github.com/user/node-app \
     --output ./deploy
   ```

2. Create a new Git repository, commit the contents of `./deploy/node-app`, and push it:

   ```bash
   cd deploy/node-app
   git init
   git remote add origin https://github.com/your-org/node-app-gitops.git
   git add .
   git commit -m "Initial GitOps deployment"
   git push -u origin main
   ```

3. Edit `argocd/application.yaml` to set `spec.source.repoURL` to the new GitOps repository URL:

   ```yaml
   spec:
     source:
       repoURL: https://github.com/your-org/node-app-gitops.git
   ```

4. Apply the Application in your ArgoCD-managed cluster:

   ```bash
   kubectl apply -f argocd/application.yaml
   ```

ArgoCD will then sync the Helm chart and deploy your application following GitOps principles.

### Testing

Run all unit tests:

```bash
make test
```

Current tests cover:

- **Application detection** (`internal/detector/detector_test.go`).
- **Dockerfile generation** (`internal/generator/dockerfile_test.go`).
- **Helm chart generation** (`internal/generator/helm_test.go`).

### Development

- **Build**:

  ```bash
  make build
  ```

- **CI helper**:

  ```bash
  ./scripts/ci.sh
  ```

### Kubernetes & GitOps Best Practices

- Immutable, parameterised deployments via Helm.
- Separate **application source repo** and **GitOps config repo**.
- ArgoCD `Application` CRD pointing at the GitOps repo (`repoURL`) and chart path (`helm`).
- Automated sync policy with self-healing and pruning enabled.
- Resource requests/limits, probes, labels, and optional HPA included by default.

