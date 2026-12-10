# 層間 gRPC 存取控制

## 範圍

本服務的 gRPC 連接埠(預設 `9090`,service 層在 layered 部署為 `9091`)**只承載層間流量**:

- controller → service
- service → repository

對外 API 是 HTTP(REST / GraphQL),由使用者 JWT 驗證(`internal/middleware/auth.go`)。
gRPC 上註冊的 `UserService` / `AuthService` 是層與層之間的內部介面,不做使用者身分判斷,
因此 gRPC 連接埠不應對外開放,也不以使用者 JWT 驗證,而是以**部署共享密鑰**驗證呼叫端是同一套部署的另一層。

| 流量 | 驗證方式 |
|---|---|
| 使用者 → HTTP API(所有模式) | 使用者 JWT |
| 層 → 層 gRPC(layered / k8s) | 共享密鑰 `GRPC_SHARED_SECRET` |
| monolithic 模式的 gRPC 連接埠 | 同上(共享密鑰);不對主機發布 |

## 設定

| 環境變數 | 說明 |
|---|---|
| `GRPC_SHARED_SECRET` | 共享密鑰,**至少 32 字元,無預設值**。協定為 gRPC(`ARCANA_DEPLOYMENT_PROTOCOL=grpc`,亦為預設)時,未設定或過短程序會拒絕啟動。所有層必須設成同一個值。 |
| `ARCANA_GRPC_REFLECTION_ENABLED` | 預設 `false`。只有在開發環境明確設為 `true` 時才註冊 gRPC reflection。 |

產生密鑰:

```bash
openssl rand -hex 32
```

## 協定(跨語言一致)

與其他 arcana-cloud-* 實作相同:

- metadata key:`x-internal-auth`,值為共享密鑰。
- 伺服器端對收到的值與設定值各取 SHA-256,以常數時間比較。
- 缺少、重複或不符 → `UNAUTHENTICATED`;伺服器未設定密鑰時一律拒絕。
- unary 與 stream 呼叫都經過驗證 interceptor。
- 層間 client(`internal/grpc/client`)由 interceptor 自動附帶密鑰。

## 部署

- **Docker Compose**:gRPC 連接埠改用 `expose`,只在 compose 內部網路可達,不再 `ports` 發布到主機。
  `deployment/docker/*.yaml` 以 `${GRPC_SHARED_SECRET:?...}` 要求必須提供。
- **Kubernetes**:在 `arcana-cloud-secrets` Secret 中加入 `GRPC_SHARED_SECRET`
  (見 `deployment/kubernetes/layered/kustomization.yaml`)。Service 維持 ClusterIP。
- **CI**:Jenkins layered gRPC 階段與 kind smoke test 每次執行都產生新的隨機密鑰,不寫入版控。

## 密鑰輪替

共享密鑰為單一值,輪替時需同時更新所有層並重新部署(滾動更新期間新舊層可能短暫互相拒絕)。

## 後續可選強化

- mTLS(`ARCANA_GRPC_TLS_ENABLED` 已有伺服器端 TLS 設定,可延伸為雙向驗證)。
