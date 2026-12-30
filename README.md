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

## Mission 3: share the links through Redis

Links must live outside the app Pods. The app (`shortener:v2`) stores them in Redis when the environment variable `REDIS_ADDR` is set (for example `redis:6379`), and in memory otherwise. Its log prints which store it uses.

Write these yourself:

- `k8s/redis.yaml`: a Deployment (1 replica, image `redis:8`, port 6379) and a Service named `redis`
- `k8s/deployment.yaml`: image `localhost/shortener:v2`, `replicas: 2` again, and `REDIS_ADDR` set for the container (`kubectl explain deployment.spec.template.spec.containers.env`)

```sh
docker build -t shortener:v2 .
minikube image load localhost/shortener:v2
kubectl apply -f k8s/
kubectl logs -l app=shortener   # expect "store: redis redis:6379"
```

Repeat the Mission 1 and Mission 2 checks. Both should pass now. Then delete the Redis Pod instead:

```sh
kubectl delete pod -l app=redis
```

Open an old short URL. What happened? Redis is a Pod too.

## Mission 4: keep Redis data across Pod restarts

Redis writes its data to `/data` inside the container. That directory dies with the Pod. Give it a disk that lives outside the Pod.

Write these yourself in `k8s/redis.yaml`:

- a PersistentVolumeClaim named `redis-data` asking for `1Gi` with access mode `ReadWriteOnce` (`kubectl explain persistentvolumeclaim.spec`)
- in the Redis Deployment, a volume that uses the claim (`kubectl explain deployment.spec.template.spec.volumes.persistentVolumeClaim`) and a mount of it at `/data` (`kubectl explain deployment.spec.template.spec.containers.volumeMounts`)

```sh
kubectl apply -f k8s/
kubectl get pvc   # STATUS should be Bound
```

Shorten a URL, delete the Redis Pod, and open the short URL again. It should still work.

Now set `replicas: 2` for Redis and apply. Does the second Redis Pod start? If it does, do both Pods hold the same links?

## Mission 5: use it from your browser

The app (`shortener:v3`) now serves a form at `/`. But the Service only has an IP inside the cluster, so your browser cannot reach it.

Change `k8s/service.yaml` so the Service is also reachable from outside the cluster (`kubectl explain service.spec.type`). Then:

```sh
docker build -t shortener:v3 .
minikube image load localhost/shortener:v3
# set image: localhost/shortener:v3 in k8s/deployment.yaml
kubectl apply -f k8s/
kubectl get svc shortener          # what changed in TYPE and PORT(S)?
minikube service shortener --url   # prints a URL you can open
```

Open the URL, shorten a link, and click the result.

Look at the short URL you got. Would you send that to a friend? What would you need to serve it at a plain name like `http://short.local/<code>`?

## Mission 6: serve it at a name

An Ingress is a rule like "requests for host `short.local` go to Service `shortener`". An Ingress controller (here nginx, from a minikube addon) reads those rules and does the routing. One controller can serve many apps by name.

```sh
minikube addons enable ingress
kubectl -n ingress-nginx get svc ingress-nginx-controller
```

Write `k8s/ingress.yaml` yourself: host `short.local`, every path to Service `shortener` port 8000 (`kubectl explain ingress.spec.rules`). Set `ingressClassName: nginx`. Then put the Service back to `type: ClusterIP`: the controller is now the only way in.

```sh
kubectl apply -f k8s/
kubectl get ingress
minikube service ingress-nginx-controller -n ingress-nginx --url   # keep it open; the first URL is HTTP
```

Map the name to your machine, then open `http://short.local:<port>/` in the browser:

```sh
echo '127.0.0.1 short.local' | sudo tee -a /etc/hosts
```

Without `/etc/hosts`, try `curl -H 'Host: short.local' http://127.0.0.1:<port>/` and then the same URL without `-H`. Why does one fail?

## Mission 7: two Redis Pods

Mission 4 ended with a question you skipped. Try it now. Set `replicas: 2` in the Redis Deployment in `k8s/redis.yaml`.

```sh
kubectl apply -f k8s/
kubectl get pods -l app=redis -o wide
```

Shorten a few URLs from the browser, then open each one several times. Then look inside each Redis Pod:

```sh
kubectl exec <redis-pod> -- redis-cli keys '*'
kubectl exec <redis-pod> -- ls -l /data
```

Do both Pods hold the same links? Both Pods mount the same disk. Is that good or bad here? What would each Redis Pod need instead?

Set `replicas` back to `1` when you are done.

## Mission 8: one disk per Redis Pod

A Deployment gives every Pod the same volume, so two Redis Pods overwrite each other's `dump.rdb`. Run Redis with 2 replicas where each Pod gets its own disk and a fixed name (`redis-0`, `redis-1`). Use a StatefulSet (a workload like a Deployment that gives each Pod a stable name and its own PersistentVolumeClaim).

```sh
kubectl apply -f k8s/
kubectl get pods -l app=redis
kubectl get pvc
```

Each Pod should have its own PVC. Delete `redis-1` and check that it comes back with the same name and the same PVC.

Now shorten and open links several times. Do links still go missing? Each Pod has its own disk, but who copies data from one Redis to the other?

## Mission 9: let Redis copy itself

Kubernetes never copies data between Pods. Redis does it itself: one primary takes writes, and a replica copies from it (`replicaof <host> <port>`). Make `redis-1` a replica of `redis-0`, and make the app talk to `redis-0` only.

Each Pod needs an address of its own, like `redis-0.redis`. Check whether it resolves now:

```sh
kubectl run curl --rm -it --image=curlimages/curl -- sh
nslookup redis-0.redis
```

```sh
kubectl exec redis-1 -- redis-cli info replication   # expect role:slave
kubectl exec redis-1 -- redis-cli keys '*'
```

Shorten and open links several times. Do they still go missing? Then delete `redis-0`. What happens to new shortens while it is gone?

## Pitfalls

- podman names images `localhost/<name>`, so manifests must use `image: localhost/shortener:v1`.
- `minikube image load <name>` needs `podman.socket`. Without it, load a tar: `podman save localhost/shortener:v1 -o tmp/shortener.tar && minikube image load tmp/shortener.tar`.
- The image shows `46 years ago` because the distroless base fixes build timestamps. It is harmless.
- Rootless podman cannot open ports below 1024 (`net.ipv4.ip_unprivileged_port_start = 1024`), so the Ingress is reached on a high port through `minikube service`, not on port 80.
- The ingress nginx starts one worker per CPU, and on reload it can hit the node's 2048-process limit (`pthread_create() failed` in its log, requests hang). Fix: `kubectl -n ingress-nginx patch cm ingress-nginx-controller --type merge -p '{"data":{"worker-processes":"2"}}'` and `kubectl -n ingress-nginx rollout restart deploy/ingress-nginx-controller`.
