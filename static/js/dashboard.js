// static/js/dashboard.js

// 1. INICIALIZAÇÃO
document.addEventListener('DOMContentLoaded', function() {
    // Verifica se há mensagens de sucesso/erro na URL para mostrar Toast
    const params = new URLSearchParams(window.location.search);

    // DEBUG: Veja o que aparece no Console do navegador (F12)
    console.log("URL Params:", window.location.search);
    console.log("Has Error?", params.has('error'));
    console.log("Error Msg:", params.get('error'));
    
    if (params.has('success')) {
        // Pega a mensagem da URL, ou usa uma padrão se estiver vazia
        const msg = params.get('success') || 'Operation completed successfully!';
        showToast('Success', msg, 'success');
        
        // (Opcional) Limpa a URL para não mostrar o toast de novo ao atualizar a página
        window.history.replaceState({}, document.title, window.location.pathname);
    }
    
    if (params.has('error')) {
        // --- CORREÇÃO AQUI ---
        // Antes estava fixo: 'Houve um problema na operação.'
        // Agora lê o que veio do backend:
        const msg = params.get('error') || 'There was a problem with the operation.';
        showToast('Error', msg, 'error');
        
        window.history.replaceState({}, document.title, window.location.pathname);
    }
});

// 2. FUNÇÃO DE PAGINAÇÃO INTELIGENTE
function goToPage(pageNum) {
    if (!pageNum || pageNum < 1) return;
    const url = new URL(window.location.href);
    url.searchParams.set('page', pageNum);
    window.location.href = url.toString();
}

// 3. CHECKBOXES E BULK ACTIONS
function toggleSelectAll() {
    const checked = document.getElementById('selectAll').checked;
    document.querySelectorAll('.vm-check').forEach(c => c.checked = checked);
    updateBulkCounter();
}

function updateBulkCounter() {
    const count = document.querySelectorAll('.vm-check:checked').length;
    const countDisplay = document.getElementById('selectedCount');
    const bulkDisplay = document.getElementById('bulkCountDisplay');
    const actionsDiv = document.getElementById('bulkActions');

    if (countDisplay) countDisplay.innerText = count;
    if (bulkDisplay) bulkDisplay.innerText = count;
    
    if (actionsDiv) {
        if (count > 0) {
            actionsDiv.style.display = 'block';
            actionsDiv.classList.add('d-block');
        } else {
            actionsDiv.style.display = 'none';
            actionsDiv.classList.remove('d-block');
        }
    }
}

// 4. MODAIS E AJAX

// Modal Update (Status Individual)
function openUpdateModal(id, hostname, status, note) {
    document.getElementById('updateVmName').innerText = hostname;
    document.getElementById('singleUpdateForm').action = '/update/' + id;
    
    const statusSelect = document.getElementById('modalStatus');
    if(statusSelect) statusSelect.value = status;
    
    const noteInput = document.getElementById('modalNote');
    if(noteInput) noteInput.value = note || '';

    // Reset de erros visuais e valores
    const hoursInput = document.getElementById('modalHours');
    if (hoursInput) {
        hoursInput.value = "0";
        hoursInput.classList.remove('is-invalid');
    }

    // Captura os parâmetros de query atuais para preservar os filtros
    const urlParams = new URLSearchParams(window.location.search);
    const currentQuery = urlParams.toString();
    const queryInput = document.getElementById('modalCurrentQuery');
    if (queryInput) {
        queryInput.value = currentQuery;
    }
}

// Validação extra no submit do Modal Update
document.getElementById('singleUpdateForm')?.addEventListener('submit', function(e) {
    const hours = parseFloat(document.getElementById('modalHours').value);
    const status = document.getElementById('modalStatus').value;
    
    // Regra: Não pode concluir sem informar horas
    if (status === 'COMPLETED' && (isNaN(hours) || hours <= 0)) {
        e.preventDefault();
        const hInput = document.getElementById('modalHours');
        hInput.classList.add('is-invalid');
        alert('To mark as Completed, enter the hours spent.');
    }
});

// Captura os parâmetros de query quando o modal Bulk é aberto
document.getElementById('modalBulk')?.addEventListener('show.bs.modal', function() {
    const urlParams = new URLSearchParams(window.location.search);
    const currentQuery = urlParams.toString();
    const queryInput = document.getElementById('bulkCurrentQuery');
    if (queryInput) {
        queryInput.value = currentQuery;
    }
});

// --- AQUI ESTÁ A CORREÇÃO PRINCIPAL ---
// Modal Histórico Unificado (Timeline)
function loadHistory(id, hostname) {
    const titleEl = document.getElementById('historyVmName');
    const container = document.getElementById('historyContent');
    
    if(titleEl) titleEl.innerText = hostname;
    container.innerHTML = '<div class="text-center py-3 text-muted"><div class="spinner-border spinner-border-sm text-primary"></div> Loading complete audit...</div>';

    fetch('/history/' + id)
        .then(r => {
            if (!r.ok) throw new Error("HTTP Error");
            return r.json();
        })
        .then(data => {
            if (!data || data.length === 0) {
                container.innerHTML = '<div class="text-muted p-3 text-center">No events recorded.</div>';
                return;
            }

            let html = '';
            // Agora iteramos sobre os itens da TimelineItem (title, desc, color...)
            data.forEach(item => {
                let dateStr = item.date;
                try { dateStr = new Date(item.date).toLocaleString('pt-BR'); } catch(e){}

                // Badge de duração (apenas para itens que tem duração)
                let durationBadge = '';
                if (item.duration) {
                    durationBadge = `<span class="badge bg-light text-dark border ms-2" style="font-size:0.7em">⏱ ${item.duration}</span>`;
                }

                // Cor da borda baseada no tipo (danger, success, primary)
                let borderClass = 'border-' + (item.color || 'secondary'); 

                // Ícone (fallback se vier vazio)
                let iconClass = item.icon || 'bi-circle-fill';

                html += `
                <div class="timeline-item">
                    <div class="timeline-dot bg-${item.color || 'secondary'} text-white d-flex align-items-center justify-content-center" 
                         style="width: 24px; height: 24px; left: -32px; top: 0px; border-radius: 50%;">
                        <i class="bi ${iconClass}" style="font-size: 0.7em;"></i>
                    </div>
                    
                    <div class="card border-0 shadow-sm mb-3">
                        <div class="card-body p-2 border-start border-4 ${borderClass}">
                            <div class="d-flex justify-content-between align-items-center">
                                <strong class="text-${item.color || 'dark'}">${item.title}</strong>    
                                <small class="text-muted" style="font-size:0.75em">${dateStr}</small>
                            </div>
                            
                            <div class="small mt-1 text-secondary d-flex align-items-center">
                                <i class="bi bi-person-fill me-1"></i> ${item.user || 'System'} 
                                ${durationBadge}
                            </div>
                            
                            ${item.desc ? `<div class="text-muted small mt-2 pt-2 border-top">${item.desc}</div>` : ''}
                        </div>
                    </div>
                </div>`;
            });
            container.innerHTML = html;
        })
        .catch(err => {
            console.error(err);
            container.innerHTML = '<div class="text-danger p-3 text-center">Error loading history.</div>';
        });
}

// Modal Incidente
function setupIncidentModal(id, hostname) {
    const idInput = document.getElementById('incVmId');
    if (idInput) {
        idInput.value = id;
    } else {
        console.error("Critical Error: Element 'incVmId' not found in DOM.");
        return; 
    }

    const modalEl = document.getElementById('modalIncident');
    if (modalEl) {
        const titleEl = modalEl.querySelector('.modal-title');
        if (titleEl) {
            titleEl.innerText = "⚠ Report Incident: " + hostname;
        }
    }
}

// 5. ORDENAÇÃO DE TABELA
function sortTable(n) {
    var table, rows, switching, i, x, y, shouldSwitch, dir, switchcount = 0;
    table = document.getElementById("vmTable");  
    if(!table) return;

    switching = true;
    dir = "asc";  

    while (switching) {
        switching = false;
        rows = table.rows;
        for (i = 1; i < (rows.length - 1); i++) {
            shouldSwitch = false;
            x = rows[i].getElementsByTagName("TD")[n];
            y = rows[i + 1].getElementsByTagName("TD")[n];
            
            if(!x || !y) continue;  

            let xVal = x.innerText.toLowerCase();
            let yVal = y.innerText.toLowerCase();

            if (dir == "asc") {
                if (xVal > yVal) { shouldSwitch = true; break; }
            } else if (dir == "desc") {
                if (xVal < yVal) { shouldSwitch = true; break; }
            }
        }
        
        if (shouldSwitch) {
            rows[i].parentNode.insertBefore(rows[i + 1], rows[i]);
            switching = true;
            switchcount++;
        } else {
            if (switchcount == 0 && dir == "asc") {
                dir = "desc";
                switching = true;
            }
        }
    }
    updateSortIcons(n, dir);
}

function updateSortIcons(colIndex, dir) {
    document.querySelectorAll('thead th i').forEach(i => i.remove());
    const ths = document.querySelectorAll('thead th');
    if (ths[colIndex]) {
        const icon = document.createElement('i');
        icon.className = dir === 'asc' ? 'bi bi-arrow-up-short float-end' : 'bi bi-arrow-down-short float-end';
        ths[colIndex].appendChild(icon);
    }
}

// 6. UTILITÁRIOS (TOASTS)
function showToast(title, message, type = 'info') {
    const toastEl = document.getElementById('liveToast');
    if(!toastEl) return;

    const titleEl = document.getElementById('toastTitle');
    const msgEl = document.getElementById('toastMessage');
    const header = toastEl.querySelector('.toast-header');
    
    if(header) {
        header.classList.remove('bg-success', 'bg-danger', 'text-white');
        if(type === 'success') header.classList.add('bg-success', 'text-white');
        if(type === 'error') header.classList.add('bg-danger', 'text-white');
    }
    
    if(titleEl) titleEl.innerText = title;
    if(msgEl) msgEl.innerText = message;
    
    if (typeof bootstrap !== 'undefined') {
        const toast = new bootstrap.Toast(toastEl);
        toast.show();
    }
}

// 7. FUNÇÕES DE BACKUP (GOOGLE DRIVE)
function triggerBackup() {
    const btn = document.getElementById('btnSync');
    if (!btn) return; // Segurança caso o botão não exista na tela

    // Trava o botão e muda o texto para loading
    const originalContent = btn.innerHTML;
    btn.disabled = true;
    btn.innerHTML = '<span class="spinner-border spinner-border-sm" role="status" aria-hidden="true"></span> Sending...';
    
    fetch('/backup/trigger', { method: 'POST' })
        .then(response => {
            if (!response.ok) {
                throw new Error('Server response error');
            }
            return response.json();
        })
        .then(data => {
            // Usa a função showToast que já existe no dashboard.js
            showToast('Backup Started', data.message || 'The process is running in the background.', 'success');
            
            // Recarrega a página após 2s para atualizar a cor do botão (se necessário)
            setTimeout(() => {
                window.location.reload();
            }, 2000);
        })
        .catch(err => {
            console.error('Erro no backup:', err);
            showToast('Error', 'Failed to start backup. Check the logs.', 'error');
            
            // Restaura o botão em caso de erro
            btn.disabled = false;
            btn.innerHTML = '<i class="bi bi-cloud-arrow-up-fill"></i> Sync Drive';
        });
}

// ... (resto do arquivo acima) ...

// Função para disparar o Sync do Forklift via POST
function triggerSync() {
    // Cria um formulário temporário
    const form = document.createElement('form');
    form.method = 'POST';
    form.action = '/sync/forklift';
    
    // Adiciona ao corpo da página e envia
    document.body.appendChild(form);
    form.submit();
}

// Função unificada para aplicar todos os filtros
function applyFilters() {
    // 1. Coleta os valores dos inputs
    const cluster = document.getElementById('filterCluster').value;
    const wave = document.getElementById('filterWave').value;
    const status = document.getElementById('filterStatus').value;
    const hostname = document.getElementById('filterHostname').value;
    const type = document.getElementById('filterType').value; // <--- NOVO

    // 2. Monta a URL com Query Params
    const params = new URLSearchParams();
    
    if (cluster) params.append('cluster', cluster);
    if (wave) params.append('wave', wave);
    if (status) params.append('status', status);
    if (hostname) params.append('hostname', hostname);
    if (type) params.append('type', type); // <--- NOVO

    // 3. Recarrega a página
    window.location.href = '/dashboard?' + params.toString();
}

// Dispara a atualização de status das migrações (mtv_watcher)
// static/js/dashboard.js

function triggerStatusSync() {
    const btn = document.querySelector('button[onclick="triggerStatusSync()"]');
    if(btn) {
        btn.disabled = true;
        btn.innerHTML = '<span class="spinner-border spinner-border-sm"></span> Sincronizando...';
    }

    fetch('/sync/status', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        }
    })
    .then(response => {
        if (!response.ok) throw new Error('Falha na sincronização');
        return response.json();
    })
    .then(data => {
        alert(data.message); // Mostra "230 VMs atualizadas" num popup
        window.location.reload(); // Recarrega o Dashboard para mostrar os novos status
    })
    .catch(error => {
        console.error('Erro:', error);
        alert('Erro ao sincronizar com o Forklift.');
        if(btn) {
            btn.disabled = false;
            btn.innerText = 'Sincronizar Agora';
        }
    });
}