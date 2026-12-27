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

## Mission 2: is one replica enough?

The Service sends each request to either Pod, and each Pod keeps its own `map` in memory. So try one Pod only.

Change `replicas` to `1` in `k8s/deployment.yaml` and apply it.

```sh
kubectl apply -f k8s/
kubectl get pods
```

Shorten a URL and confirm `curl -i shortener:8000/<code>` always works. Then kill the Pod.

```sh
kubectl delete pod -l app=shortener
kubectl get pods   # a new Pod appears
```

Open the same short URL again. What happened, and why did a new Pod appear? Where should the links live so that any Pod, old or new, can find them?

## Pitfalls

- podman names images `localhost/<name>`, so manifests must use `image: localhost/shortener:v1`.
- `minikube image load <name>` needs `podman.socket`. Without it, load a tar: `podman save localhost/shortener:v1 -o tmp/shortener.tar && minikube image load tmp/shortener.tar`.
- The image shows `46 years ago` because the distroless base fixes build timestamps. It is harmless.
