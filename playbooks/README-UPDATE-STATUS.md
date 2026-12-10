# Playbooks para Atualizar Status de VM

Este documento explica como usar os playbooks para atualizar o status de uma VM.

## Problema Comum

Se você recebe o erro: `VM 'lalabr-proxy-sq-01' não encontrada`, isso pode significar:

1. **O hostname não existe no banco** - Verifique no banco de dados
2. **O nome está diferente** - Maiúsculas/minúsculas, espaços, etc.
3. **A busca não encontrou** - Pode estar em outra página do dashboard

## Soluções Disponíveis

### 1. Playbook Melhorado (HTML parsing) - `configure-update-status.yml`

**Melhorias:**
- Múltiplos métodos para extrair o ID do HTML
- Melhor debug e mensagens de erro
- Salva HTML para inspeção manual

**Como usar:**
```bash
ansible-playbook playbooks/configure-update-status.yml -e "target_vm_name=lalabr-proxy-sq-01" -e "target_status=MIGRATING"
```

**Limitações:**
- Depende do parsing do HTML (pode quebrar se o HTML mudar)
- Se a VM estiver em outra página, não vai encontrar

### 2. Playbook com API JSON (RECOMENDADO) - `configure-update-status-api.yml`

**Vantagens:**
- Usa API JSON (muito mais confiável)
- Não depende do HTML
- Retorna dados estruturados
- Busca exata e parcial disponíveis

**Como usar:**
```bash
ansible-playbook playbooks/configure-update-status-api.yml -e "target_vm_name=lalabr-proxy-sq-01" -e "target_status=MIGRATING"
```

**Endpoints API criados:**
- `GET /api/vm?hostname=xxx` - Busca exata (retorna 404 se não encontrar)
- `GET /api/vms?hostname=xxx` - Busca parcial (retorna lista)

**Recomendação:** Use este playbook sempre que possível.

## Diagnosticar o Problema

### 1. Verificar se a VM existe no banco

```sql
-- Busca exata (case-insensitive)
SELECT id, hostname, status FROM vms WHERE LOWER(hostname) = LOWER('lalabr-proxy-sq-01');

-- Busca parcial
SELECT id, hostname, status FROM vms WHERE hostname ILIKE '%lalabr-proxy-sq-01%';

-- Listar todas as VMs similares
SELECT id, hostname, status FROM vms WHERE hostname ILIKE '%proxy%' ORDER BY hostname;
```

### 2. Usar a API para testar

```bash
# 1. Fazer login e obter cookie
curl -c /tmp/cookies.txt -b /tmp/cookies.txt -k -X POST \
  https://app.migrationtracker.com.br:8443/login \
  -d "username=admin&password=1q2w3e"

# 2. Buscar VM exata
curl -b /tmp/cookies.txt -k \
  "https://app.migrationtracker.com.br:8443/api/vm?hostname=lalabr-proxy-sq-01"

# 3. Buscar VM parcial (se não encontrou exata)
curl -b /tmp/cookies.txt -k \
  "https://app.migrationtracker.com.br:8443/api/vms?hostname=lalabr-proxy-sq-01"
```

### 3. Verificar o HTML salvo

Se usar o playbook HTML, verifique o arquivo:
```bash
cat /tmp/debug_dashboard_lalabr-proxy-sq-01.html | grep -i "lalabr-proxy-sq-01"
```

## Configuração

Edite as variáveis no início do playbook:

```yaml
vars:
  api_url: "https://app.migrationtracker.com.br:8443"
  admin_user: "admin"
  admin_pass: "1q2w3e"
  
  target_vm_name: "lalabr-proxy-sq-01"  # Nome EXATO do hostname
  target_status: "MIGRATING"  # Status desejado
  note: "Hook via Ansible"  # Nota opcional
```

## Status Válidos

Os status disponíveis são:
- `PRE_CHECK`
- `APPROVED`
- `MIGRATING`
- `CUTOVER`
- `POS_CHECK`
- `COMPLETED`
- `ROLLBACK`

## Exemplo Completo

```bash
# Atualizar status para MIGRATING
ansible-playbook playbooks/configure-update-status-api.yml \
  -e "target_vm_name=lalabr-proxy-sq-01" \
  -e "target_status=MIGRATING" \
  -e "note=Iniciando migração via Ansible"
```

## Troubleshooting

### Erro: "VM não encontrada"

1. Verifique o nome exato no banco (case-sensitive no banco, mas case-insensitive na busca)
2. Use a busca parcial se não tiver certeza do nome completo
3. Verifique se a VM não foi deletada (soft delete)

### Erro: "Falha ao obter cookie"

1. Verifique usuário e senha
2. Verifique se a URL da API está correta
3. Verifique se o servidor está acessível

### Erro: "ID não pôde ser extraído" (apenas playbook HTML)

1. Use o playbook com API JSON (`configure-update-status-api.yml`)
2. Verifique o HTML salvo em `/tmp/debug_dashboard_*.html`
3. O HTML pode ter mudado de formato

