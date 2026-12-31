# url-shortener

URL短縮サービスを作りながら Kubernetes を学ぶ。Kubernetes の機能は、アプリがそれを必要とする問題にぶつかったときにだけ導入する。

目標は、GCP や Azure のようなマネージドクラウドが裏で何をしているかを理解すること。Cloud Run や Cloud SQL などのサービスは、このリポジトリで手で組む replica・ディスク・failover を隠している。

## セットアップ

devShell に入る（`direnv allow` または `nix develop`）。`minikube`、`kubectl`、`go`、`yamlfmt`、`podman` を動かす `docker` ラッパーが使える。

```sh
systemctl --user enable --now podman.socket
minikube start
```

## Mission 1: クラスタで動かす

`k8s/deployment.yaml`（replica 2）と `k8s/service.yaml` を自分で書く。

```sh
docker build -t shortener:v1 .
minikube image load localhost/shortener:v1
kubectl apply -f k8s/
```

クラスタ内の使い捨て Pod から試す。`kubectl port-forward` は1つの Pod に固定されるので、バグが隠れてしまう。

```sh
kubectl run curl --rm -it --image=curlimages/curl -- sh
curl -X POST -d url=https://kubernetes.io shortener:8000/shorten
curl -i shortener:8000/<code>
```

2つ目の `curl` を何度か実行する。何かが壊れる。なぜ？　答えは次のミッション。

## Mission 2: replica は1つで足りる？

Service は各リクエストをどちらかの Pod に送り、各 Pod は自分のメモリに `map` を持っている。なので Pod を1つだけにしてみる。

`k8s/deployment.yaml` の `replicas` を `1` にして apply する。

```sh
kubectl apply -f k8s/
kubectl get pods
```

URL を短縮し、`curl -i shortener:8000/<code>` が毎回成功することを確かめる。次に Pod を消す。

```sh
kubectl delete pod -l app=shortener
kubectl get pods   # 新しい Pod が現れる
```

同じ短縮URLをもう一度開く。何が起きた？　なぜ新しい Pod が現れた？　古い Pod でも新しい Pod でもリンクを見つけられるには、リンクをどこに置けばいい？

## Mission 3: Redis でリンクを共有する

リンクは app の Pod の外に置く必要がある。app（`shortener:v2`）は環境変数 `REDIS_ADDR`（例：`redis:6379`）が設定されていれば Redis に、なければメモリに保存する。どちらを使っているかはログに出る。

次を自分で書く：

- `k8s/redis.yaml`：Deployment（replica 1、image `redis:8`、port 6379）と `redis` という名前の Service
- `k8s/deployment.yaml`：image を `localhost/shortener:v2` に、`replicas: 2` に戻し、コンテナに `REDIS_ADDR` を設定する（`kubectl explain deployment.spec.template.spec.containers.env`）

```sh
docker build -t shortener:v2 .
minikube image load localhost/shortener:v2
kubectl apply -f k8s/
kubectl logs -l app=shortener   # "store: redis redis:6379" が出るはず
```

Mission 1 と Mission 2 の確認をもう一度やる。今度はどちらも通るはず。次に Redis の Pod を消す：

```sh
kubectl delete pod -l app=redis
```

古い短縮URLを開く。何が起きた？　Redis も Pod である。

## Mission 4: Pod が再起動しても Redis のデータを残す

Redis はコンテナ内の `/data` にデータを書く。このディレクトリは Pod と一緒に消える。Pod の外にあるディスクを渡す。

`k8s/redis.yaml` に次を自分で書く：

- `redis-data` という名前の PersistentVolumeClaim。容量 `1Gi`、access mode `ReadWriteOnce`（`kubectl explain persistentvolumeclaim.spec`）
- Redis の Deployment に、その claim を使う volume（`kubectl explain deployment.spec.template.spec.volumes.persistentVolumeClaim`）と、それを `/data` にマウントする設定（`kubectl explain deployment.spec.template.spec.containers.volumeMounts`）

```sh
kubectl apply -f k8s/
kubectl get pvc   # STATUS が Bound になるはず
```

URL を短縮し、Redis の Pod を消し、短縮URLをもう一度開く。まだ動くはず。

次に Redis を `replicas: 2` にして apply する。2つ目の Redis Pod は起動する？　起動したなら、両方の Pod は同じリンクを持っている？

## Mission 5: ブラウザから使う

app（`shortener:v3`）は `/` でフォームを返すようになった。しかし Service はクラスタ内の IP しか持たないので、ブラウザから届かない。

`k8s/service.yaml` を変えて、Service にクラスタの外からも届くようにする（`kubectl explain service.spec.type`）。そのあと：

```sh
docker build -t shortener:v3 .
minikube image load localhost/shortener:v3
# k8s/deployment.yaml の image を localhost/shortener:v3 にする
kubectl apply -f k8s/
kubectl get svc shortener          # TYPE と PORT(S) の何が変わった？
minikube service shortener --url   # 開ける URL が表示される
```

URL を開き、リンクを短縮して、結果をクリックする。

得られた短縮URLを見る。それを友達に送る？　`http://short.local/<code>` のような分かりやすい名前で出すには何が必要？

## Mission 6: 名前で公開する

Ingress は「ホスト `short.local` へのリクエストは Service `shortener` へ」のようなルール。Ingress controller（ここでは minikube のアドオンの nginx）がそのルールを読んで振り分ける。1つの controller で複数のアプリを名前で出し分けられる。

```sh
minikube addons enable ingress
kubectl -n ingress-nginx get svc ingress-nginx-controller
```

`k8s/ingress.yaml` を自分で書く：ホスト `short.local`、すべてのパスを Service `shortener` の port 8000 へ（`kubectl explain ingress.spec.rules`）。`ingressClassName: nginx` を設定する。そして Service を `type: ClusterIP` に戻す。これで controller が唯一の入口になる。

```sh
kubectl apply -f k8s/
kubectl get ingress
minikube service ingress-nginx-controller -n ingress-nginx --url   # 開いたままにする。最初の URL が HTTP
```

名前を自分のマシンに向けてから、ブラウザで `http://short.local:<port>/` を開く：

```sh
echo '127.0.0.1 short.local' | sudo tee -a /etc/hosts
```

`/etc/hosts` を使わない場合は、`curl -H 'Host: short.local' http://127.0.0.1:<port>/` を試し、次に `-H` なしで同じ URL を試す。なぜ片方は失敗する？

## Mission 7: Redis の Pod を2つにする

Mission 4 の最後の問いを飛ばしていたので、ここで試す。`k8s/redis.yaml` の Redis の Deployment を `replicas: 2` にする。

```sh
kubectl apply -f k8s/
kubectl get pods -l app=redis -o wide
```

ブラウザでいくつか URL を短縮し、それぞれを何度か開く。次に各 Redis Pod の中を見る：

```sh
kubectl exec <redis-pod> -- redis-cli keys '*'
kubectl exec <redis-pod> -- ls -l /data
```

両方の Pod は同じリンクを持っている？　両方の Pod が同じディスクをマウントしている。ここではそれは良いこと？悪いこと？　各 Redis Pod には代わりに何が必要？

終わったら `replicas` を `1` に戻す。

## Mission 8: Redis の Pod ごとにディスクを持たせる

Deployment はすべての Pod に同じ volume を渡すので、2つの Redis Pod が互いの `dump.rdb` を上書きする。各 Pod が自分のディスクと固定の名前（`redis-0`、`redis-1`）を持つ形で、Redis を replica 2 で動かす。StatefulSet（Deployment に似ているが、各 Pod に固定の名前と専用の PersistentVolumeClaim を与えるワークロード）を使う。

```sh
kubectl apply -f k8s/
kubectl get pods -l app=redis
kubectl get pvc
```

各 Pod が自分の PVC を持っているはず。`redis-1` を消し、同じ名前・同じ PVC で戻ってくることを確かめる。

次に、リンクを何度か短縮して開く。まだリンクが消える？　各 Pod は自分のディスクを持っているが、Redis から Redis へデータをコピーするのは誰？

## Mission 9: Redis に自分でコピーさせる

Kubernetes は Pod 間でデータをコピーしない。Redis が自分でやる：1つの primary が書き込みを受け、replica がそこからコピーする（`replicaof <host> <port>`）。`redis-1` を `redis-0` の replica にし、app は `redis-0` だけと話すようにする。

各 Pod には `redis-0.redis` のような自分専用のアドレスが必要。いま名前解決できるか確かめる：

```sh
kubectl run curl --rm -it --image=curlimages/curl -- sh
nslookup redis-0.redis
```

```sh
kubectl exec redis-1 -- redis-cli info replication   # role:slave が出るはず
kubectl exec redis-1 -- redis-cli keys '*'
```

リンクを何度か短縮して開く。まだ消える？　次に `redis-0` を消す。それが落ちている間、新しい短縮はどうなる？

## Mission 10: Redis にパスワードをかける

いまはクラスタ内のどの Pod からでも Redis を読み書きできる。

```sh
kubectl run curl --rm -it --image=redis:8 -- redis-cli -h redis-0.redis keys '*'
```

Redis にパスワードを設定する。app（`shortener:v4`）は環境変数 `REDIS_PASSWORD` があればそれで接続する。パスワードはイメージにもマニフェストにも直接書かない。Secret（パスワードなどの機密値を保存し、Pod に環境変数やファイルとして渡す Kubernetes のオブジェクト）を使う。

```sh
docker build -t shortener:v4 .
minikube image load localhost/shortener:v4
kubectl apply -f k8s/
```

確認：上の `redis-cli` が `NOAUTH` で拒否され、短縮とリダイレクトは動き、`redis-1` の `info replication` が引き続き `master_link_status:up` になる。

Secret は暗号化されている？　`kubectl get secret <name> -o yaml` で中身を見てみる。

## Mission 11: 起動直後の Pod にリクエストを送らない

app（`shortener:v5`）は起動してから準備ができるまで 20 秒かかる（環境変数 `WARMUP` で変えられる）。その間はどのリクエストにも `503 warming up` を返す。準備ができると `GET /healthz` が `200 ok` を返す。

`k8s/deployment.yaml` の image を `localhost/shortener:v5` にして apply し、クラスタ内から叩き続けながら app の Pod を1つ消す。

```sh
kubectl run curl --rm -it --image=curlimages/curl -- sh
while true; do curl -s -o /dev/null -w "%{http_code}\n" shortener:8000/; sleep 0.5; done
```

```sh
kubectl delete pod <shortener の Pod を1つ>
```

`503` が混ざるはず。準備ができていない Pod には Service がリクエストを送らないようにする。readinessProbe（kubelet が定期的に Pod を確かめ、失敗している間は Service の送り先から外す仕組み）を使う。

確認：同じ手順で Pod を消しても `503` が出ず、新しい Pod が `kubectl get pods` で `0/1` から `1/1` になる。

準備はできたあとで app が固まったら（リクエストに一切応えなくなったら）、Kubernetes は気づける？

## Mission 12: 固まった Pod を作り直す

app（`shortener:v6`）は `POST /freeze` を受けると固まり、以後どのリクエストにも応えなくなる（バグで固まった状態の再現）。image を `localhost/shortener:v6` にして apply し、両方の Pod を固める。

```sh
kubectl run freeze --rm -i --restart=Never --image=curlimages/curl -- sh -c "for ip in $(kubectl get pod -l app=shortener -o jsonpath='{.items[*].status.podIP}'); do curl -s -X POST \$ip:8000/freeze; done"
```

```sh
kubectl get pods -l app=shortener   # 0/1 になる。何分待っても戻らない
```

readinessProbe は Pod を送り先から外すだけなので、サービス全体が止まったままになる。固まった Pod を自動で作り直すようにする。livenessProbe（失敗が続くと kubelet がコンテナを再起動する仕組み）を使う。

確認：両方を固めても、少し待つと `RESTARTS` が増えて `1/1` に戻り、短縮とリダイレクトが動く。

`/freeze` を送ってから戻るまで何秒かかった？　その時間は何で決まっている？

## Mission 13: 止めずに新バージョンを出す

新機能：app（`shortener:v7`）は短縮コードを自分で選べる（`code=` を付ける。使用済みなら `409`）。

```sh
curl -X POST -d url=https://kubernetes.io -d code=k8s shortener:8000/shorten
```

クラスタ内から叩き続けながら、image を `localhost/shortener:v7` にして apply する。

```sh
while true; do curl -s -o /dev/null -w "%{http_code}\n" shortener:8000/; sleep 0.2; done
```

```sh
kubectl rollout status deploy/shortener
kubectl rollout history deploy/shortener
```

`200` 以外は出た？　Deployment は古い Pod と新しい Pod をどんな順で入れ替えた？　`kubectl explain deployment.spec.strategy` で、入れ替え方を決める設定を見る。

次に、リリースをミスする：image を存在しないタグ `localhost/shortener:v77` にして apply する。

- `kubectl get pods` はどうなる？　サービスは止まった？
- 1つ前のバージョンに戻す（`kubectl rollout --help`）。

確認：ミスしたリリース中も `200` が続き、戻したあと `code=` が使える。

## ロードマップ

ゴール：app でも Redis でも、どれか1つの Pod が落ちても短縮サービスが動き続け、リンクも消えない。そしてその理由を説明できる。そのうえで、Cloud SQL HA のようなマネージドサービスがどの部分を代わりにやってくれているか分かる。

済み：共有ストア（Redis）、永続化（PVC）、Pod ごとのディスク（StatefulSet）、レプリケーション。この先はおおよそこの順：

1. Secret：Redis のパスワードをイメージやマニフェストに書かない（Mission 10）。
2. Probe：準備できていない Pod や固まった Pod にリクエストを送らない（Mission 11）。
3. Rolling update：リンクを動かしたまま新バージョンを出す（Mission 13）。
4. Redis HA：primary が落ちたら replica が書き込みを引き継ぐ（failover）。
5. オートスケール（HPA）：負荷に応じて app の Pod 数を変える。
6. 監視：どこが遅いか、落ちているかを見る。
7. キャッシュ：よく使われるリンクを app の近くに置き、Redis の負荷を減らす。

## ハマりどころ

- podman はイメージを `localhost/<name>` と名付けるので、マニフェストは `image: localhost/shortener:v1` にする。
- `minikube image load <name>` には `podman.socket` が必要。なければ tar で読み込む：`podman save localhost/shortener:v1 -o tmp/shortener.tar && minikube image load tmp/shortener.tar`。
- distroless のベースイメージがビルド時刻を固定するので、イメージに `46 years ago` と出る。害はない。
- rootless podman は 1024 未満のポートを開けない（`net.ipv4.ip_unprivileged_port_start = 1024`）ので、Ingress には port 80 ではなく `minikube service` 経由の高いポートで届く。
- ingress の nginx は CPU ごとに worker を1つ起動し、reload 時にノードの 2048 プロセス上限に当たることがある（ログに `pthread_create() failed`、リクエストが固まる）。対処：`kubectl -n ingress-nginx patch cm ingress-nginx-controller --type merge -p '{"data":{"worker-processes":"2"}}'` と `kubectl -n ingress-nginx rollout restart deploy/ingress-nginx-controller`。
