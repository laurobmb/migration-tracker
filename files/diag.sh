#!/bin/bash

echo "================================================================="
echo "               DIAGNÓSTICO DE AMBIENTE ANSIBLE                   "
echo "================================================================="

echo -e "\n[1] Identificação do Usuário e SO"
echo "---------------------------------"
echo "Usuário atual: $(whoami)"
echo "Diretório atual: $(pwd)"
if [ -f /etc/os-release ]; then
    grep PRETTY_NAME /etc/os-release
fi

echo -e "\n[2] Ambiente Python (Which & Version)"
echo "-------------------------------------"
echo "Which python3: $(which python3)"
python3 --version
echo "Which pip3: $(which pip3)"

echo -e "\n[3] Caminhos do Python (Sys.path)"
echo "--------------------------------"
# Isso mostra onde o Python está procurando bibliotecas
python3 -c "import sys; print('\n'.join(sys.path))"

echo -e "\n[4] Bibliotecas Críticas Instaladas (PIP --USER)"
echo "----------------------------------------------"
# Verifica o que está instalado no seu usuário local
pip3 list --user | grep -E "ansible|psycopg|kubernetes|openshift|requests" || echo "Nenhuma lib encontrada no --user"

echo -e "\n[5] Bibliotecas Críticas Instaladas (SISTEMA GLOBAL)"
echo "--------------------------------------------------"
# Tenta listar global, se falhar é porque precisa de sudo ou não tem acesso
pip3 list 2>/dev/null | grep -E "ansible|psycopg|kubernetes|openshift|requests" || echo "Erro ou vazio no global"

echo -e "\n[6] Versão e Configuração do Ansible"
echo "-----------------------------------"
ansible --version

echo -e "\n[7] Collections Instaladas"
echo "--------------------------"
ansible-galaxy collection list | grep -E "community.postgresql|community.general|kubernetes.core"

echo -e "\n[8] Verificação de Arquivos Locais"
echo "---------------------------------"
if [ -f ".env" ]; then
    echo "Arquivo .env encontrado."
    echo "Permissões: $(ls -l .env | awk '{print $1, $3, $4}')"
    # Verifica se a variável existe sem mostrar a senha
    if grep -q "^DB_PASSWORD=" .env; then
        echo "Conteúdo: Variável DB_PASSWORD encontrada."
    elif grep -q "^DB_PASS=" .env; then
        echo "Conteúdo: Variável DB_PASS encontrada."
    else
        echo "AVISO: Variável de senha NÃO encontrada no .env (verifique o nome exato)."
    fi
else
    echo "ERRO: Arquivo .env NÃO encontrado neste diretório."
fi

echo -e "\n[9] Teste de Importação Rápida (Python)"
echo "--------------------------------------"
python3 -c "import psycopg2; print('Psycopg2: OK - ' + psycopg2.__file__)" 2>/dev/null || echo "Psycopg2: FALHOU"
python3 -c "import kubernetes; print('Kubernetes: OK - ' + kubernetes.__file__)" 2>/dev/null || echo "Kubernetes: FALHOU"

echo "================================================================="
echo "                          FIM DO LOG                             "
echo "================================================================="