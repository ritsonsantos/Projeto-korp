# Desafio Korp — DevOps

Projeto desenvolvido como parte do **Desafio Korp**, com o objetivo de construir, containerizar, disponibilizar e monitorar uma aplicação HTTP utilizando ferramentas e práticas de DevOps.

## 🚀 Sobre o projeto

O projeto consiste em uma aplicação HTTP desenvolvida em **Go**, executando na porta `8080`, disponibilizada externamente através de um **NGINX** na porta `80`.

Além da aplicação, o ambiente conta com:

* **Docker** para containerização;
* **Docker Compose** para orquestração dos serviços;
* **NGINX** como reverse proxy;
* **Prometheus** para coleta de métricas;
* **Grafana** para visualização das métricas;
* **Ansible** para automatização da configuração e provisionamento do ambiente.

A aplicação disponibiliza o endpoint:

```text
GET /projeto-korp
```

Retornando um JSON com o nome do projeto e o horário atual em UTC.

Exemplo:

```json
{
  "nome": "Projeto Korp",
  "horario": "2026-08-08T20:15:30Z"
}
```

---

## 🏗️ Arquitetura

```text
                    ┌─────────────────┐
                    │     Cliente     │
                    └────────┬────────┘
                             │
                             │ HTTP :80
                             ▼
                    ┌─────────────────┐
                    │      NGINX      │
                    │  Reverse Proxy  │
                    └────────┬────────┘
                             │
                             │ HTTP :8080
                             ▼
                    ┌─────────────────┐
                    │   Go HTTP       │
                    │    Server       │
                    └─────────────────┘


          ┌──────────────────┐
          │    Prometheus    │
          │      :9090       │
          └────────┬─────────┘
                   │
                   │ Métricas
                   ▼
          ┌──────────────────┐
          │     Grafana      │
          │      :3000       │
          └──────────────────┘
```

Todos os serviços são executados em uma rede Docker dedicada chamada:

```text
korp-network
```

### Containers

| Container                  | Função                   | Porta  |
| -------------------------- | ------------------------ | ------ |
| `http-server-projeto-korp` | Aplicação HTTP em Go     | `8080` |
| `nginx-korp`               | Reverse proxy            | `80`   |
| `prometheus-korp`          | Coleta de métricas       | `9090` |
| `grafana-korp`             | Dashboard e visualização | `3000` |

---

## 📁 Estrutura do projeto

```text
projeto-korp/
├── app/
│   ├── main.go
│   ├── go.mod
│   └── Dockerfile
│
├── nginx/
│   └── nginx.conf
│
├── prometheus/
│   └── prometheus.yml
│
├── grafana/
│   └── provisioning/
│       └── datasources/
│           └── datasource.yml
│
├── ansible/
│   ├── inventory.ini
│   ├── site.yml
│   └── templates/
│
└── compose.yml
```

---

## 🐹 Aplicação Go

A aplicação foi desenvolvida em Go e possui um servidor HTTP executando na porta `8080`.

Endpoint principal:

```text
GET /projeto-korp
```

Resposta:

```json
{
  "nome": "Projeto Korp",
  "horario": "<horário atual em UTC>"
}
```

O horário é gerado dinamicamente pela aplicação.

---

## 🐳 Docker

A aplicação foi containerizada utilizando um `Dockerfile`.

A imagem da aplicação é utilizada pelo Docker Compose para criar o container:

```text
http-server-projeto-korp
```

A comunicação entre os serviços ocorre através da rede Docker:

```text
korp-network
```

---

## 🔀 NGINX

O NGINX foi utilizado como **reverse proxy**.

O fluxo de acesso é:

```text
Cliente
   │
   │ HTTP :80
   ▼
NGINX
   │
   │ HTTP :8080
   ▼
Go HTTP Server
```

Dessa forma, o usuário não precisa acessar diretamente a porta `8080` da aplicação.

O acesso principal pode ser realizado através de:

```text
http://localhost/projeto-korp
```

---

## 📊 Prometheus

O **Prometheus** foi utilizado para monitoramento e coleta de métricas do ambiente.

O serviço é disponibilizado na porta:

```text
9090
```

A configuração do Prometheus está localizada em:

```text
prometheus/prometheus.yml
```

---

## 📈 Grafana

O **Grafana** foi utilizado para visualizar as métricas coletadas pelo Prometheus.

O serviço é disponibilizado na porta:

```text
3000
```

O datasource do Prometheus é configurado automaticamente através do provisioning:

```text
grafana/provisioning/datasources/datasource.yml
```

---

## ⚙️ Ansible

O provisionamento do ambiente foi automatizado utilizando **Ansible**.

O objetivo foi permitir que as principais etapas do projeto fossem executadas de forma automatizada, incluindo:

* criação da rede Docker;
* preparação do ambiente;
* build das imagens;
* execução dos containers;
* configuração do Docker Compose;
* configuração do NGINX;
* configuração do monitoramento;
* validação do endpoint HTTP.

O playbook foi executado com sucesso, finalizando com:

```text
failed=0
```

---

## ▶️ Como executar

### 1. Clonar o repositório

```bash
git clone <URL_DO_REPOSITORIO>
cd projeto-korp
```

### 2. Executar o provisionamento

```bash
ansible-playbook -i ansible/inventory.ini ansible/site.yml
```

O Ansible será responsável pela configuração do ambiente.

---

## 🐳 Executando manualmente com Docker Compose

Caso queira executar o projeto diretamente pelo Docker Compose:

```bash
docker compose up -d --build
```

Para verificar os serviços:

```bash
docker compose ps
```

Para visualizar os logs:

```bash
docker compose logs
```

Para acompanhar os logs de um serviço específico:

```bash
docker compose logs -f http-server-projeto-korp
```

---

## 🔎 Validação

Após iniciar os containers, podemos verificar se o endpoint está funcionando:

```bash
curl http://localhost/projeto-korp
```

Resposta esperada:

```json
{
  "nome": "Projeto Korp",
  "horario": "2026-08-08T20:15:30Z"
}
```

Também é possível verificar os containers:

```bash
docker compose ps
```

Resultado esperado:

```text
http-server-projeto-korp
nginx-korp
prometheus-korp
grafana-korp
```

---

## 🌐 Acessos

Após a inicialização do ambiente:

| Serviço    | Endereço                        |
| ---------- | ------------------------------- |
| Aplicação  | `http://localhost/projeto-korp` |
| Prometheus | `http://localhost:9090`         |
| Grafana    | `http://localhost:3000`         |

---

## 🛠️ Tecnologias utilizadas

* Go
* Docker
* Docker Compose
* NGINX
* Prometheus
* Grafana
* Ansible
* Linux / WSL2
* Git / GitHub

---

## 🎯 Objetivos demonstrados

Este projeto demonstra conhecimentos práticos em:

* Containerização de aplicações;
* Criação de imagens Docker;
* Docker Compose;
* Comunicação entre containers;
* Redes Docker;
* Reverse proxy com NGINX;
* Monitoramento com Prometheus;
* Visualização de métricas com Grafana;
* Automação de infraestrutura com Ansible;
* Execução de aplicações Linux;
* Git e versionamento de código;
* Automação e práticas de DevOps.

---

## 📌 Resultado

O desafio resultou em um ambiente totalmente containerizado e automatizado, contendo uma aplicação HTTP em Go, NGINX como reverse proxy e uma stack de monitoramento utilizando Prometheus e Grafana.

O provisionamento do ambiente também foi automatizado com Ansible, permitindo reproduzir a configuração de forma padronizada.

**Projeto desenvolvido para fins de estudo e demonstração de conhecimentos em DevOps.**
