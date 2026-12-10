# COMANDOS

## Comando para coletar todos os arquivos
tree . ; find . -type f \( -name "*.go" -o -name "*.html" -o -name "*.js" -o -name "*.css" -o -name "*.j2" -o -name "*.yaml" -o -name "*.yml" -o -name "*.md" -o -name "podmanfile" -o -name "*.csv" -o -name "*.sh" -o -name "*.json" \) -exec sh -c 'printf "\n====================== INÍCIO: %s ======================\n" "$1"; cat "$1"; printf "\n======================== FIM: %s =========================\n\n" "$1"' _ {} \;

find . -type f \( -name "*.html"\) -exec sh -c 'printf "\n====================== INÍCIO: %s ======================\n" "$1"; cat "$1"; printf "\n======================== FIM: %s =========================\n\n" "$1"' _ {} \;


## Iniciando um postgres container para testes
sudo ls -l /tmp/database
sudo rm -rf /tmp/database
mkdir /tmp/database
podman run -it --rm --name migration_tracker-db -e POSTGRES_DB=migration_tracker -e POSTGRES_USER=migration_user -e POSTGRES_PASSWORD=1q2w3e -p 5432:5432 --log-level=debug -v /tmp/database:/var/lib/postgresql/:Z postgres:latest

## Para administracao do migration tracker

go build -o admin-cli ./cmd/admin

./admin-cli -init_db
./admin-cli -seed-catalog
./admin-cli -populate -reset
./admin-cli -new-user -username="admin" -password="1q2w3e" -perfil="admin"
./admin-cli -new-user -username="lagomes" -password="1q2w3e" -perfil="admin"
./admin-cli -new-user -username="liz" -password="1q2w3e" -perfil="user"

./admin-cli -backup
./admin-cli -backup -path /tmp/meus_backups

## Para compilar a ferramenta de gestao
go build -o migration-tracker ./cmd/api

./migration-tracker

## Monitoramento

curl -i http://localhost:8080/healthz
curl -i http://localhost:8080/readyz
curl http://localhost:8080/metrics
curl -s http://localhost:8080/metrics | grep migration_tracker

### Se retornar erro (exit code != 0), o script para
curl -f -s http://localhost:8080/readyz > /dev/null && echo "✅ App Pronta" || echo "❌ App não está pronta."

## Usando podman compose
podman-compose up -d --build

### 1. Inicia banco de dados
podman exec migration-tracker-api ./admin-cli -init_db

### 2. Popular catálogo de erros (Produção)
podman exec migration-tracker-api ./admin-cli -seed-catalog

### 3. (Opcional) Popular dados fake e resetar
podman exec migration-tracker-api ./admin-cli -populate -reset

### 4. Criar Usuários
podman exec migration-tracker-api ./admin-cli -new-user -username="admin" -password="1q2w3e" -perfil="admin"
podman exec migration-tracker-api ./admin-cli -new-user -username="lagomes" -password="1q2w3e" -perfil="admin"
podman exec migration-tracker-api ./admin-cli -new-user -username="liz" -password="1q2w3e" -perfil="user"

# 5. Fazer Backup (Opcional - salva dentro do container, ideal usar volume)
podman exec migration-tracker-api ./admin-cli -backup
podman exec migration-tracker-api ./admin-cli -backup -path /tmp/meus_backups

# 5. Fazer restore (Opcional - salva dentro do container, ideal usar volume)
podman compose exec app ./admin-cli -restore /app/backups/backup_20251225_120000.tar.


# Como usar os novos comandos locais:

1. **Setup Completo (Tudo de uma vez):**
make cli-setup

*Isso roda o init_db, seed-catalog e cria os 3 usuários.*
2. **Resetar e criar dados fake:**
make cli-seed

3. **Fazer Backup Padrão:**
make cli-backup

4. **Fazer Backup em pasta específica:**
make cli-backup-custom PATH_BKP=/tmp/meus_backups

5. **Restaurar Backup:**
make cli-restore FILE=/tmp/backup_migration_tracker_2025...tar.gz
