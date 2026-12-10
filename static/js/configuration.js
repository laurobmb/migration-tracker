document.addEventListener('DOMContentLoaded', function() {
    // 1. Detectar qual aba deve ser aberta pela URL (ex: /config?tab=backup)
    const params = new URLSearchParams(window.location.search);
    const activeTab = params.get('tab');

    if (activeTab) {
        // Busca o botão da aba pelo ID (ex: backup-tab)
        const tabButton = document.getElementById(activeTab + '-tab');
        
        if (tabButton) {
            // Usa a API do Bootstrap 5 para ativar a aba
            const tab = new bootstrap.Tab(tabButton);
            tab.show();
        }
    }
});

function testIntegration(channel, btnElement) {
    // 1. Guarda o texto original e trava o botão para evitar múltiplos cliques
    const originalText = btnElement.innerHTML;
    
    // Define o estado de "Carregando"
    btnElement.disabled = true;
    btnElement.innerHTML = '<span class="spinner-border spinner-border-sm" role="status" aria-hidden="true"></span> Sending...';

    // 2. Faz a requisição ao Backend
    fetch('/config/test?channel=' + channel, { method: 'POST' })
        .then(response => response.json())
        .then(data => {
            if(data.error) {
                // Se o backend retornou erro (ex: configuração vazia)
                showToast('Configuration Error', data.error, 'error');
            } else {
                // Sucesso
                showToast('Success', data.message, 'success');
            }
        })
        .catch(err => {
            // Erro de rede ou servidor fora do ar
            console.error(err);
            showToast('Network Error', 'Failed to communicate with server.', 'error');
        })
        .finally(() => {
            // 3. Restaura o botão independente de sucesso ou erro
            btnElement.disabled = false;
            btnElement.innerHTML = originalText;
        });
}

// Função para copiar o conteúdo das caixas de código
function copyToClipboard(btnElement) {
    // Encontra a tag <code> irmã do botão
    const codeBlock = btnElement.parentElement.querySelector('code');
    const text = codeBlock.innerText;

    navigator.clipboard.writeText(text).then(() => {
        // Feedback visual
        const originalHtml = btnElement.innerHTML;
        btnElement.innerHTML = '<i class="bi bi-check2 text-success"></i>';
        setTimeout(() => {
            btnElement.innerHTML = originalHtml;
        }, 2000);
    }).catch(err => {
        console.error('Error copying:', err);
    });
}