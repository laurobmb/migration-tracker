/**
 * Configura o modal de Incidentes (Unificado para Detalhes e Edição).
 * * @param {string} mode - 'edit' (Aberto) ou 'view' (Fechado)
 * @param {string} id - ID do incidente
 * @param {string} description - Descrição do erro
 * @param {string} severity - Gravidade
 * @param {string} kpID - ID do Problema Conhecido (ex: "5") ou "0"
 * @param {string} resNotes - Notas de resolução (apenas para view)
 */
function setupModal(mode, id, description, severity, kpID, resNotes) {
    const form = document.getElementById('formDetails');
    const header = document.getElementById('modalHeader');
    const title = document.getElementById('modalTitle');
    const btnSave = document.getElementById('btnSave');
    
    // Referência aos campos do formulário
    const elSev = document.getElementById('editSeverity');
    const elDesc = document.getElementById('editDescription');
    const elKp = document.getElementById('editKnownProblem'); // Select
    const elResDiv = document.getElementById('divResolution');
    const elResTxt = document.getElementById('viewResolution');

    // Preenche os valores nos campos
    elDesc.value = description;
    elSev.value = severity;
    elKp.value = kpID || "0"; // Seleciona o ID correto no dropdown
    elResTxt.value = resNotes || "";

    if (mode === 'view') {
        // --- MODO VISUALIZAÇÃO (RESOLVIDO) ---
        // Configura o modal para apenas leitura
        
        form.action = '#'; 
        title.innerHTML = '<i class="bi bi-eye"></i> History (Closed)';
        
        // Estilo visual (Cinza)
        header.className = 'modal-header bg-secondary text-white';
        btnSave.style.display = 'none'; // Esconde botão salvar

        // Trava todos os campos de edição
        elSev.disabled = true;
        elDesc.readOnly = true;
        elKp.disabled = true; // Impede mudar a classificação no modo leitura

        // Mostra a nota de resolução
        elResDiv.style.display = 'block';

    } else {
        // --- MODO EDIÇÃO (ABERTO) ---
        // Configura o modal para permitir alterações
        
        form.action = '/incident/update/' + id;
        title.innerHTML = '<i class="bi bi-pencil-square"></i> Edit Incident';
        
        // Estilo visual (Azul)
        header.className = 'modal-header bg-primary text-white';
        btnSave.style.display = 'block';

        // Destrava os campos
        elSev.disabled = false;
        elDesc.readOnly = false;
        elKp.disabled = false; // Permite mudar a classificação

        // Esconde a nota de resolução (pois ainda não foi resolvido)
        elResDiv.style.display = 'none';
    }
}

/**
 * Configura o modal de Resolução.
 * Apenas aponta o formulário para a rota correta com o ID.
 * @param {string} id - ID do incidente
 */
function setupResolve(id) {
    document.getElementById('formResolve').action = '/incident/resolve/' + id;
}

/**
 * Aplica os filtros da tela de Incidentes recarregando a página.
 */
function applyIncidentFilters() {
    // 1. Coleta os valores dos inputs
    const hostname = document.getElementById('filterHostname').value;
    const problem = document.getElementById('filterProblem').value;
    const user = document.getElementById('filterUser').value;
    const status = document.getElementById('filterStatus').value;
    
    // --- NOVO: Coleta a Severidade ---
    const severity = document.getElementById('filterSeverity').value;

    // 2. Monta os parâmetros URL
    const params = new URLSearchParams();

    if (hostname) params.append('hostname', hostname);
    if (problem) params.append('problem', problem);
    if (user) params.append('user', user);
    if (status) params.append('status', status);
    
    // --- NOVO: Adiciona a Severidade na URL se selecionada ---
    if (severity) params.append('severity', severity);
    
    // 3. Redireciona
    window.location.href = '/incidents?' + params.toString();
}