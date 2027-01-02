# SeaweedFS S3-Test- und Self-Hosted-Grundlage

Dieses Verzeichnis enthält eine schlanke Docker-Compose-Konfiguration für **SeaweedFS `4.60`** (`chrislusf/seaweedfs:4.60`, Apache-2.0, Multi-Arch `linux/amd64` und `linux/arm64`) im Single-Node-Modus (`weed mini`).

- **Kein Zwang für Desktop-Nutzer:** Die reguläre lokale Radix-Desktop-Installation startet weiterhin standardmäßig mit `RADIX_STORAGE_BACKEND=local` ohne Docker, S3 oder Internetverbindung.
- **Sicherheit & Netzwerk:** Es wird ausschließlich der S3-Gateway-Port auf `127.0.0.1` gebunden (Standard `8333`). Admin-UI, WebDAV, Iceberg, Lance, MQ-Broker und automatische Bucket-Erzeugung sind explizit abgeschaltet (`-admin.ui=false -webdav=false -mq.broker=false -s3.autoCreateBucket=false -s3.port.iceberg=0 -s3.port.lance=0`); Healthchecks prüfen `/readyz`. Zugangsdaten werden über Umgebungsvariablen oder eine lokale, von Git ignorierte `.env`-Datei übergeben.

## 1. Vorbereiten und Starten

```sh
cd deploy/seaweedfs
cp .env.example .env
# In .env eigene lokale Entwicklungs-/Test-Zugangsdaten setzen!
docker compose up -d --wait
```

Status und Healthcheck prüfen:

```sh
docker compose ps
```

## 2. Radix mit SeaweedFS starten

```sh
export RADIX_STORAGE_BACKEND=s3
export RADIX_S3_ENDPOINT=http://127.0.0.1:8333
export RADIX_S3_REGION=us-east-1
export RADIX_S3_BUCKET=radix-media
export RADIX_S3_ALLOW_INSECURE_HTTP=true
export RADIX_S3_ACCESS_KEY_ID="<dein-access-key>"
export RADIX_S3_SECRET_ACCESS_KEY="<dein-secret-key>"

./bin/radix --data-dir /tmp/radix-s3-dev --no-browser
```

> **Hinweis zu TLS:** `RADIX_S3_ALLOW_INSECURE_HTTP=true` ist ausschließlich für lokale/interne Endpunkte (`127.0.0.1`, `localhost`, internes Docker-Netz) zulässig. Für entfernte S3-Endpunkte erzwingt Radix zwingend `https://` mit TLS 1.2+.

## 3. Live-Integrationstests ausführen

```sh
cd apps/api
RADIX_S3_TEST_ENDPOINT=http://127.0.0.1:8333 \
RADIX_S3_TEST_BUCKET=radix-media \
RADIX_S3_TEST_ACCESS_KEY_ID="<dein-access-key>" \
RADIX_S3_TEST_SECRET_ACCESS_KEY="<dein-secret-key>" \
CGO_ENABLED=0 go test -count=1 -v ./internal/storage -run TestS3Live
```

## 4. Stoppen (Daten bleiben im Volume erhalten)

```sh
cd deploy/seaweedfs
docker compose down
```

Nur bei bewusst gewünschtem Löschen des eigenen isolierten Test-Volumes:

```sh
docker compose down -v
```
