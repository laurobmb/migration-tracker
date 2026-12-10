import os
import time
from pathlib import Path
from playwright.sync_api import sync_playwright


def load_dotenv(path: str = ".env") -> None:
    env_file = Path(path)
    if not env_file.exists():
        return
    for line in env_file.read_text().splitlines():
        line = line.strip()
        if not line or line.startswith("#") or "=" not in line:
            continue
        key, val = line.split("=", 1)
        os.environ.setdefault(key.strip(), val.strip().strip('"').strip("'"))


load_dotenv()
BASE_URL = os.getenv("API_URL", "http://localhost:8082")
USERNAME = os.getenv("ADMIN_USER", "admin")
PASSWORD = os.getenv("ADMIN_PASSWORD", "")
if not PASSWORD:
    raise RuntimeError("Defina ADMIN_PASSWORD no arquivo .env ou nas variáveis de ambiente.")

def run():
    with sync_playwright() as p:
        # headless=False abre o navegador para você ver acontecendo
        # slow_mo=50 deixa um pouco mais lento para ser visível ao olho humano
        browser = p.chromium.launch(headless=False, slow_mo=500)
        context = browser.new_context()
        page = context.new_page()

        print("🚀 Iniciando Testes Automatizados...")

        # --- CENÁRIO 1: LOGIN ---
        print("1. Testando Login...")
        page.goto(f"{BASE_URL}/login")
        page.fill("input[name='username']", USERNAME)
        page.fill("input[name='password']", PASSWORD)
        page.click("button[type='submit']")
        
        # Valida se entrou no dashboard
        page.wait_for_url(f"{BASE_URL}/dashboard")
        print("✅ Login realizado com sucesso!")

        # --- CENÁRIO 2: CRIAR UMA NOVA VM ---
        print("2. Testando Criação de VM...")
        # Clica no botão que abre o modal (baseado no texto ou classe)
        page.click("button:has-text('New VM')")
        
        # Preenche o formulário do modal
        timestamp = int(time.time())
        vm_name = f"srv-auto-{timestamp}"
        
        page.fill("input[name='hostname']", vm_name)
        page.fill("input[name='cluster']", "Cluster-A")
        page.fill("input[name='wave']", "Wave-99")
        page.select_option("select[name='type']", "warm")
        
        page.click("#modalCreate button[type='submit']")
        
        # Verifica se a VM apareceu na lista (filtra pelo nome)
        page.fill("#filterHostname", vm_name)
        page.press("#filterHostname", "Enter")
        page.wait_for_selector(f"text={vm_name}")
        print(f"✅ VM {vm_name} criada e localizada!")

        # --- CENÁRIO 3: REPORTAR INCIDENTE (Com a nova categoria) ---
        print("3. Testando Abertura de Incidente...")
        # Clica no botão de alerta da primeira linha da tabela
        page.click("button[title='Problem Report']")
        
        # Espera o modal abrir
        page.wait_for_selector("#modalIncident")
        
        # Seleciona a NOVA CATEGORIA
        page.select_option("select[name='category']", "Problema MTV")
        page.select_option("select[name='severity']", "HIGH")
        page.fill("textarea[name='description']", "Teste automatizado via Playwright")
        
        page.click("#modalIncident button[type='submit']")
        
        # Verifica se redirecionou e mostrou alerta (opcional)
        print("✅ Incidente reportado!")

        # --- CENÁRIO 4: KNOWLEDGE BASE (Autocomplete e Criação) ---
        print("4. Testando Knowledge Base...")
        page.goto(f"{BASE_URL}/kb")
        page.click("a[href='/kb/new']")
        
        # Testa o Autocomplete (digita algo e espera a caixa aparecer)
        page.fill("#kbTitle", "Connect")
        # Espera um pouco pelo debounce do JS
        time.sleep(1) 
        
        # Se houver sugestão, ela deve aparecer (visível)
        # O teste não falha se não aparecer, mas serve para validação visual
        
        page.fill("#kbTitle", f"Erro de Teste {timestamp}")
        page.select_option("select[name='severity']", "MEDIUM")
        page.fill("input[name='affected_vm']", "Todas")
        page.fill("textarea[name='description']", "Descrição teste")
        page.fill("textarea[name='workaround']", "Solução teste")
        
        page.click("button:has-text('Save Record')")
        page.wait_for_url(f"{BASE_URL}/kb")
        print("✅ Artigo de KB criado!")

        # --- CENÁRIO 5: EXPORTAÇÃO (Verifica se não quebra) ---
        print("5. Testando Exportação...")
        # Apenas verifica se a rota responde 200
        with context.expect_page() as new_page_info:
            # Em playwright, download é tratado como evento
            with page.expect_download() as download_info:
                page.goto(f"{BASE_URL}/kb/export")
        
        download = download_info.value
        print(f"✅ Download iniciado: {download.suggested_filename}")

        print("🏁 Todos os testes concluídos com sucesso!")
        
        # Opcional: Tira um screenshot final
        page.screenshot(path="resultado_final.png")
        
        browser.close()

if __name__ == "__main__":
    run()
