# url-shortener

Learn Kubernetes by building a URL shortener. Add a Kubernetes feature only when the app runs into a problem that needs it.

## Setup

Enter the devShell (`direnv allow` or `nix develop`). It provides `minikube`, `kubectl`, `go`, `yamlfmt`, and a `docker` wrapper that runs `podman`.

```sh
systemctl --user enable --now podman.socket
minikube start
```

## Mission 1: run it on the cluster

Write `k8s/deployment.yaml` (2 replicas) and `k8s/service.yaml` yourself.

```sh
docker build -t shortener:v1 .
minikube image load localhost/shortener:v1
kubectl apply -f k8s/
```

Try it from a throwaway Pod inside the cluster. `kubectl port-forward` sticks to one Pod, so it would hide the bug.

```sh
kubectl run curl --rm -it --image=curlimages/curl -- sh
curl -X POST -d url=https://kubernetes.io shortener:8000/shorten
curl -i shortener:8000/<code>
```

Run the second `curl` several times. Something breaks. Why? The answer is the next mission.

## Pitfalls

- podman names images `localhost/<name>`, so manifests must use `image: localhost/shortener:v1`.
- `minikube image load <name>` needs `podman.socket`. Without it, load a tar: `podman save localhost/shortener:v1 -o tmp/shortener.tar && minikube image load tmp/shortener.tar`.
- The image shows `46 years ago` because the distroless base fixes build timestamps. It is harmless.
