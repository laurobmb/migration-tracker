// static/js/kpi.js

// 1. Variável Global para controlar instâncias
let charts = {};

window.charts = charts;

document.addEventListener('DOMContentLoaded', function() {
    
    if (!window.kpiData) return;

    const data = window.kpiData;
    const statusData = data.status || {};
    const waveData = data.wave || {};
    const dailyData = data.daily || {};
    const capacityData = data.capacity || {};
    const avgStageData = data.avgStageTimes || {};
    const histogramData = data.leadTimeHistogram || {};
    const preCheckData = data.preCheckHist || {};
    const cutoverData = data.cutoverHist || {};
    const postCheckData = data.postCheckHist || {};
    const incStats = data.incidentStats || []; // Novo dado
    const typeData = data.typeCount || {}; // Cold vs Warm
    const incidentDurationData = data.incidentDurationHist || {}; // Tempo de incidentes

    const colors = {
        success: '#28a745', warning: '#ffc107', danger: '#dc3545', info: '#0d6efd',
        gray: '#6c757d', lightGray: '#d6d8d9', blueLight: '#b8daff', greenLight: '#c3e6cb',
        purple: '#6f42c1', orange: '#fd7e14'
    };

    const commonResponsiveOptions = {
        responsive: true,
        maintainAspectRatio: false
    };

    // 2. FUNÇÃO QUE EVITA MEMORY LEAK E LOOP VISUAL
    function createOrUpdateChart(canvasId, config) {
        const ctx = document.getElementById(canvasId);
        if (!ctx) return;

        if (charts[canvasId]) {
            charts[canvasId].destroy();
        }

        charts[canvasId] = new Chart(ctx.getContext('2d'), config);
        window.charts[canvasId] = charts[canvasId];
    }

    // ---------------------------------------------
    // NOVO GRÁFICO: INCIDENTES POR MÁQUINA (STACKED)
    // ---------------------------------------------
    // Transformação dos dados para Chart.js
    if (incStats.length > 0) {
        // 1. Obter lista única de VMs (Eixo X)
        const vms = [...new Set(incStats.map(i => i.VMName))]; 
        // 2. Obter lista única de Problemas (Datasets)
        const problems = [...new Set(incStats.map(i => i.Problem))];
        
        // Paleta de cores dinâmica
        const probColors = ['#e74c3c', '#e67e22', '#f1c40f', '#3498db', '#9b59b6', '#34495e', '#16a085'];

        // 3. Montar os Datasets
        const incDatasets = problems.map((prob, index) => {
            return {
                label: prob || "Outros",
                backgroundColor: probColors[index % probColors.length],
                data: vms.map(vm => {
                    // Encontrar o count específico para esta VM e este Problema
                    const found = incStats.find(i => i.VMName === vm && i.Problem === prob);
                    return found ? found.Count : 0;
                }),
                barPercentage: 0.6,
            };
        });

        createOrUpdateChart('incidentMixChart', {
            type: 'bar',
            data: {
                labels: vms,
                datasets: incDatasets
            },
            options: {
                ...commonResponsiveOptions,
                scales: {
                    x: { stacked: true },
                    y: { stacked: true, beginAtZero: true, ticks: { stepSize: 1 } }
                },
                plugins: {
                    legend: { position: 'bottom' },
                    tooltip: { mode: 'index', intersect: false }
                }
            }
        });
    } else {
        // Fallback visual se não houver dados
        const ctxInc = document.getElementById('incidentMixChart');
        if (ctxInc && ctxInc.parentElement) {
            ctxInc.parentElement.innerHTML = '<div class="text-center text-muted py-5"><i class="bi bi-check-circle fs-1"></i><br>No incidents registered with known problems.</div>';
        }
    }


    // ---------------------------------------------
    // GRÁFICO COLD VS WARM
    // ---------------------------------------------
    const coldCount = typeData.cold || 0;
    const warmCount = typeData.warm || 0;
    
    // Debug: verificar se os dados estão chegando
    console.log('Type Data:', typeData);
    console.log('Cold:', coldCount, 'Warm:', warmCount);
    
    // Só criar o gráfico se houver dados
    if (coldCount > 0 || warmCount > 0) {
        createOrUpdateChart('typeChart', {
            type: 'doughnut',
            data: {
                labels: ['Cold', 'Warm'],
                datasets: [{
                    data: [coldCount, warmCount],
                    backgroundColor: [colors.gray, colors.warning],
                    borderWidth: 2,
                    borderColor: '#fff'
                }]
            },
            options: {
                ...commonResponsiveOptions,
                plugins: {
                    legend: {
                        position: 'bottom',
                        labels: {
                            padding: 15,
                            font: { size: 12, weight: 'bold' }
                        }
                    },
                    tooltip: {
                        callbacks: {
                            label: function(context) {
                                const label = context.label || '';
                                const value = context.parsed || 0;
                                const total = coldCount + warmCount;
                                const percentage = total > 0 ? ((value / total) * 100).toFixed(1) : 0;
                                return `${label}: ${value} (${percentage}%)`;
                            }
                        }
                    }
                }
            }
        });
    } else {
        // Mostrar mensagem se não houver dados
        const ctxType = document.getElementById('typeChart');
        if (ctxType && ctxType.parentElement) {
            ctxType.parentElement.innerHTML = '<div class="text-center text-muted py-5"><i class="bi bi-info-circle fs-1"></i><br>No data available</div>';
        }
    }

    // ---------------------------------------------
    // NOVO GRÁFICO: CATEGORIAS DE INCIDENTES
    // ---------------------------------------------
    const categoryData = data.categoryStats || {};
    
    // Extrai labels e valores
    const catLabels = Object.keys(categoryData);
    const catValues = Object.values(categoryData);

    // Cores fixas para manter consistência com o select
    // MTV (Purple), OCP (Danger/Red), OS (Info/Blue), Validation (Orange), Pre-Val (Gray)
    const catColors = [colors.purple, colors.danger, colors.info, colors.orange, colors.gray, colors.success];

    if (catLabels.length > 0) {
        createOrUpdateChart('categoryChart', {
            type: 'doughnut', // Pie ou Doughnut ficam bons aqui
            data: {
                labels: catLabels,
                datasets: [{
                    data: catValues,
                    backgroundColor: catColors,
                    borderWidth: 2,
                    borderColor: '#fff'
                }]
            },
            options: {
                ...commonResponsiveOptions,
                plugins: {
                    legend: { 
                        position: 'bottom',
                        labels: { boxWidth: 12, padding: 10, font: { size: 11 } } 
                    },
                    title: { display: false }
                }
            }
        });
    } else {
        // Fallback visual se não houver dados
        const ctxCat = document.getElementById('categoryChart');
        if (ctxCat && ctxCat.parentElement) {
            ctxCat.parentElement.innerHTML = '<div class="text-center text-muted py-5"><i class="bi bi-folder2-open fs-1"></i><br>No categorized issues.</div>';
        }
    }


    // ---------------------------------------------
    // GRÁFICOS EXISTENTES
    // ---------------------------------------------

    // 1. Status
    createOrUpdateChart('statusChart', {
        type: 'doughnut',
        data: {
            labels: Object.keys(statusData),
            datasets: [{
                data: Object.values(statusData),
                backgroundColor: [colors.warning, colors.greenLight, colors.blueLight, colors.lightGray, colors.success, colors.danger],
                borderWidth: 1
            }]
        },
        options: { ...commonResponsiveOptions, plugins: { legend: { position: 'bottom' } } }
    });

    // 2. Ondas
    const waves = Object.keys(waveData).sort();
    const completedCounts = waves.map(w => waveData[w]["COMPLETED"] || 0);
    const pendingCounts = waves.map(w => {
        const total = Object.values(waveData[w]).reduce((a, b) => a + b, 0);
        return total - (waveData[w]["COMPLETED"] || 0);
    });

    createOrUpdateChart('waveChart', {
        type: 'bar',
        data: {
            labels: waves,
            datasets: [
                { label: 'Completed', data: completedCounts, backgroundColor: colors.success },
                { label: 'Pending', data: pendingCounts, backgroundColor: colors.warning }
            ]
        },
        options: {
            ...commonResponsiveOptions,
            scales: { x: { stacked: true }, y: { stacked: true, beginAtZero: true } }
        }
    });

    // 3. Linha (Diária)
    const dates = Object.keys(dailyData).sort();
    const dailyVals = dates.map(d => dailyData[d]);

    createOrUpdateChart('lineChart', {
        type: 'line',
        data: {
            labels: dates,
            datasets: [{
                label: 'Migrações',
                data: dailyVals,
                borderColor: colors.info,
                backgroundColor: 'rgba(13, 110, 253, 0.1)',
                tension: 0.3,
                fill: true
            }]
        },
        options: {
            ...commonResponsiveOptions,
            plugins: { legend: { display: false } },
            scales: { y: { beginAtZero: true }, x: { grid: { display: false } } }
        }
    });

    // 4. Capacidade
    const capWaves = Object.keys(capacityData).sort();
    if (capWaves.length > 0) {
        const planned = capWaves.map(w => capacityData[w].Planned);
        const actual = capWaves.map(w => capacityData[w].Actual);

        createOrUpdateChart('capacityChart', {
            type: 'bar',
            data: {
                labels: capWaves,
                datasets: [
                    { label: 'Planned', data: planned, backgroundColor: colors.gray },
                    { label: 'Actual', data: actual, backgroundColor: colors.info }
                ]
            },
            options: { ...commonResponsiveOptions, scales: { y: { beginAtZero: true } } }
        });
    }

    // 5. Gargalos
    const stageOrder = ['PRE_CHECK', 'APPROVED', 'MIGRATING', 'CUTOVER'];  
    const avgValues = stageOrder.map(s => avgStageData[s] || 0);
    
    createOrUpdateChart('bottleneckChart', {
        type: 'bar',
        data: {
            labels: stageOrder,
            datasets: [{
                label: 'Average (min)',
                data: avgValues,
                backgroundColor: [colors.gray, colors.warning, colors.info],
                borderWidth: 1
            }]
        },
        options: {
            indexAxis: 'y',
            ...commonResponsiveOptions,
            plugins: { legend: { display: false } },
            scales: { x: { beginAtZero: true } }
        }
    });

    // 6. Lead Time
    const bucketOrder = ['< 30m', '30m - 1h', '1h - 2h', '> 2h'];
    const histVals = bucketOrder.map(b => histogramData[b] || 0);

    createOrUpdateChart('histogramChart', {
        type: 'bar',
        data: {
            labels: bucketOrder,
            datasets: [{
                label: 'Qty VMs',
                data: histVals,
                backgroundColor: colors.purple,
                barPercentage: 0.8
            }]
        },
        options: {
            ...commonResponsiveOptions,
            plugins: { legend: { display: false } },
            scales: { y: { beginAtZero: true } }
        }
    });

    // 7. Pre-Check
    const bucketsPre = ['< 1h', '1h - 4h', '4h - 24h', '> 24h'];
    const valPre = bucketsPre.map(b => preCheckData[b] || 0);

    createOrUpdateChart('preCheckChart', {
        type: 'bar',
        data: {
            labels: bucketsPre,
            datasets: [{
                label: 'Qty VMs',
                data: valPre,
                backgroundColor: colors.warning,
                barPercentage: 0.6
            }]
        },
        options: {
            ...commonResponsiveOptions,
            plugins: { legend: { display: false } },
            scales: { y: { beginAtZero: true } }
        }
    });

    // 8. Cutover
    const bucketsCutover = ['< 30m', '30m - 1h', '1h - 2h', '> 2h'];
    const valCutover = bucketsCutover.map(b => cutoverData[b] || 0);

    createOrUpdateChart('cutoverChart', {
        type: 'bar',
        data: {
            labels: bucketsCutover,
            datasets: [{
                label: 'Qty VMs',
                data: valCutover,
                backgroundColor: colors.info,
                barPercentage: 0.6
            }]
        },
        options: {
            ...commonResponsiveOptions,
            plugins: { legend: { display: false } },
            scales: { y: { beginAtZero: true } }
        }
    });

    // 9. Pos-Check
    const bucketsPost = ['< 15m', '15m - 30m', '30m - 1h', '> 1h'];
    const valPost = bucketsPost.map(b => postCheckData[b] || 0);

    createOrUpdateChart('postCheckChart', {
        type: 'bar',
        data: {
            labels: bucketsPost,
            datasets: [{
                label: 'Qty VMs',
                data: valPost,
                backgroundColor: colors.success,
                barPercentage: 0.6
            }]
        },
        options: {
            ...commonResponsiveOptions,
            plugins: { legend: { display: false } },
            scales: { y: { beginAtZero: true } }
        }
    });

    // 10. Tempo de Duração de Incidentes
    const bucketsIncident = ['< 1h', '1h - 4h', '4h - 24h', '> 24h'];
    const valIncident = bucketsIncident.map(b => incidentDurationData[b] || 0);

    createOrUpdateChart('incidentDurationChart', {
        type: 'bar',
        data: {
            labels: bucketsIncident,
            datasets: [{
                label: 'Qty Incidents',
                data: valIncident,
                backgroundColor: colors.danger,
                barPercentage: 0.6
            }]
        },
        options: {
            ...commonResponsiveOptions,
            plugins: { 
                legend: { display: false },
                tooltip: {
                    callbacks: {
                        label: function(context) {
                            return 'Incidents: ' + context.parsed.y;
                        }
                    }
                }
            },
            scales: { 
                y: { 
                    beginAtZero: true,
                    ticks: {
                        stepSize: 1
                    }
                } 
            }
        }
    });

    // NOVOS DADOS DE USUÁRIO
    const userMigData = data.userMigrations || {};
    const userResData = data.userResolutions || {};

    // 11. Gráfico Top Migradores (Barra Horizontal)
    const userMigLabels = Object.keys(userMigData).sort((a,b) => userMigData[b] - userMigData[a]);
    const userMigValues = userMigLabels.map(u => userMigData[u]);

    createOrUpdateChart('userMigChart', {
        type: 'bar',
        data: {
            labels: userMigLabels,
            datasets: [{
                label: 'Completed Migrations',
                data: userMigValues,
                backgroundColor: colors.info,
                borderRadius: 4
            }]
        },
        options: {
            indexAxis: 'y', // Horizontal
            ...commonResponsiveOptions,
            plugins: { legend: { display: false } },
            scales: { x: { beginAtZero: true } }
        }
    });

    // 12. Gráfico Top Resolvers (Barra Vertical)
    const userResLabels = Object.keys(userResData).sort((a,b) => userResData[b] - userResData[a]);
    const userResValues = userResLabels.map(u => userResData[u]);

    createOrUpdateChart('userResChart', {
        type: 'bar',
        data: {
            labels: userResLabels,
            datasets: [{
                label: 'Resolved Incidents',
                data: userResValues,
                backgroundColor: colors.success,
                borderRadius: 4
            }]
        },
        options: {
            ...commonResponsiveOptions,
            plugins: { legend: { display: false } },
            scales: { y: { beginAtZero: true, ticks: { stepSize: 1 } } }
        }
    });

    // 13. NOVO: Gráfico de Quebra de Falhas (Failure Breakdown)
    const countRollback = statusData['ROLLBACK'] || 0;
    const countFailed = statusData['FAILED'] || 0;

    // Só renderiza se houver algum erro para mostrar
    if (countRollback > 0 || countFailed > 0) {
        createOrUpdateChart('failureBreakdownChart', {
            type: 'doughnut',
            data: {
                labels: ['Rollback (Decision)', 'Failed (Technical)'],
                datasets: [{
                    data: [countRollback, countFailed],
                    backgroundColor: [colors.danger, '#842029'], // Vermelho vs Vinho
                    borderColor: '#fff',
                    borderWidth: 2
                }]
            },
            options: {
                ...commonResponsiveOptions,
                plugins: {
                    legend: { position: 'bottom' },
                    tooltip: {
                        callbacks: {
                            label: function(context) {
                                const val = context.parsed;
                                const total = countRollback + countFailed;
                                const pct = ((val/total)*100).toFixed(1) + '%';
                                return ` ${context.label}: ${val} (${pct})`;
                            }
                        }
                    }
                }
            }
        });
    } else {
        // Mostra mensagem de "Zero Defeitos" se não houver dados
        const ctxFail = document.getElementById('failureBreakdownChart');
        if (ctxFail && ctxFail.parentElement) {
            ctxFail.parentElement.innerHTML = `
                <div class="text-center text-success py-5">
                    <i class="bi bi-shield-check display-1"></i><br>
                    <h5 class="mt-3">100% Success Rate!</h5>
                    <p class="text-muted">No failures or rollbacks recorded.</p>
                </div>`;
        }
    }
    
});

// --- Lógica de Relatório por Email ---

// 1. Abre o modal de confirmação
function prepareEmailReport() {
    // Verifica se o Bootstrap está carregado
    if (typeof bootstrap === 'undefined') {
        alert("Error: Bootstrap JS not loaded.");
        return;
    }
    const modal = new bootstrap.Modal(document.getElementById('modalEmailReport'));
    modal.show();
}

// 2. Coleta dados e envia para o backend
function sendReport() {
    const btn = document.getElementById('btnConfirmSend');
    const originalText = btn.innerHTML;
    
    // Feedback visual de carregamento
    btn.disabled = true;
    btn.innerHTML = '<span class="spinner-border spinner-border-sm"></span> Generating images...';

    // Captura os gráficos como imagens Base64
    const chartImages = {};

    const targetCharts = [
        'statusChart', 
        'waveChart', 
        'lineChart', 
        'capacityChart', 
        'incidentMixChart',
        'categoryChart',   // <--- NOVO
        'typeChart',       // <--- NOVO
        'bottleneckChart'  // <--- NOVO
    ];

    try {
        targetCharts.forEach(id => {
            // A variável global 'charts' deve ter sido populada na criação dos gráficos
            if (window.charts && window.charts[id]) {
                chartImages[id] = window.charts[id].toBase64Image();
            }
        });

        // Captura o contexto atual dos filtros (para o título do email)
        const params = new URLSearchParams(window.location.search);
        const context = {
            cluster: params.get('cluster') || 'All',
            wave: params.get('wave') || 'All',
            range: params.get('range') || 'Custom'
        };

        // Envia para o servidor
        fetch('/kpi/send-report', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ context: context, images: chartImages })
        })
        .then(response => response.json())
        .then(data => {
            if (data.error) {
                alert('Error sending: ' + data.error);
            } else {
                alert('✅ Success! The report has been sent to your email.');
                // Fecha o modal
                const modalEl = document.getElementById('modalEmailReport');
                const modal = bootstrap.Modal.getInstance(modalEl);
                modal.hide();
            }
        })
        .catch(err => {
            console.error(err);
            alert('Communication error with server.');
        })
        .finally(() => {
            // Restaura o botão
            btn.disabled = false;
            btn.innerHTML = originalText;
        });

    } catch (e) {
        console.error("Erro na geração do relatório:", e);
        alert("There was an error processing the charts.");
        btn.disabled = false;
        btn.innerHTML = originalText;
    }
}