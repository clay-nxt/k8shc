# k8shc: Kubernetes Health Check

## Getting started
1. Download the binary
2. Make sure it is executable
3. Execute `aws-vault exec <profile>`
4. Update kube profile
5. Execute your binary

## Usage:
- `--getDeployments` gets all deployments
- `--getStatefulSets` gets all stateful sets
- `--getDaemonSets` gets all daemon sets
- `--getUnhealthyPods` gets all unhealthy pods
- `--getFlux` gets flux configuration and status for both Kustomizations and HelmReleases
- `--getFluxKustomizations` gets flux Kustomizations only
- `--getFluxHelmReleases` gets flux HelmReleases only
- `--getCronJobs` list cron data
### Optional
- `--outputFormat` outputs as json or yaml. yaml is the default
- `--namespace` select single namespace. The default is all
### ToDo

### Features ToDo
- ECR parsing and verification

## Useful 1-liners:
`k8shc --getUnhealthyPods --outputFormat=json | jq '.[] | select(.containerReason == "ImagePullBackOff")'`

### Querying Flux output with jq (json)
`--getFlux` returns a combined report with `kustomizations` and `helmReleases` keys. The single-type flags (`--getFluxKustomizations`, `--getFluxHelmReleases`) return a flat array, so drop the key and start with `.[]`.

```bash
# readyStatus for every kustomization: "name: True/False"
k8shc --getFlux --outputFormat=json | jq -r '.kustomizations[] | "\(.name): \(.readyStatus)"'

# unhealthy resources of both types, with namespace and message
k8shc --getFlux --outputFormat=json | jq '
  .kustomizations[], .helmReleases[]
  | select(.readyStatus != "True")
  | {name, namespace, readyStatus, message}'

# unhealthy but NOT suspended (skips intentionally paused resources)
k8shc --getFlux --outputFormat=json | jq '
  .kustomizations[], .helmReleases[]
  | select(.readyStatus != "True" and .suspended == false)'

# sort by suspended status (active first, suspended last)
k8shc --getFlux --outputFormat=json | jq '[.kustomizations[], .helmReleases[]] | sort_by(.suspended)'

# suspended last AND unhealthy first within each group
k8shc --getFlux --outputFormat=json | jq '[.kustomizations[], .helmReleases[]] | sort_by(.suspended, .readyStatus == "True")'

# same queries against a single-type flag (flat array, no key)
k8shc --getFluxHelmReleases --outputFormat=json | jq 'sort_by(.suspended)'

# exit non-zero if anything is unhealthy (for CI/cron checks)
k8shc --getFlux --outputFormat=json | jq -e '[.kustomizations[], .helmReleases[]] | map(select(.readyStatus != "True")) | length == 0'
```

### Querying Flux output with yq (yaml)
The default yaml output can be queried with [yq](https://github.com/mikefarah/yq) using the same paths:

```bash
# readyStatus for every kustomization: "name: True/False"
k8shc --getFlux | yq '.kustomizations[] | .name + ": " + .readyStatus'

# unhealthy resources of both types
k8shc --getFlux | yq '[.kustomizations[], .helmReleases[]] | map(select(.readyStatus != "True"))'

# sort by suspended status (active first, suspended last)
k8shc --getFlux | yq '[.kustomizations[], .helmReleases[]] | sort_by(.suspended)'

# single-type flag output is a flat array
k8shc --getFluxKustomizations | yq 'sort_by(.suspended)'
```

## Troubleshooting:
- Check `echo $KUBECONFIG` if it is empty try `export KUBECONFIG=~/.kube/config`