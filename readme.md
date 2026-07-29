# Workspace Cloud

> **Google Docs for Software**
>
> Create, run, deploy, and share AI-generated applications as easily as sharing a Google Doc.

---

# Vision

Traditional cloud providers like AWS, Azure, and GCP are built for **Big Software**—applications with thousands or millions of users.

The next wave of software will be **Small Software**:

- Internal tools
- AI-generated apps
- Workflow automations
- Team dashboards
- Personal utilities
- Temporary prototypes
- One-off business applications

These applications may only have one or a handful of users, but they should be just as easy to create and share as a Google Doc.

Workspace Cloud is the operating system for this new category.

---

# Problem Statement

Today AI can generate software quickly.

However deploying it is still difficult.

Current workflow:

Prompt
↓
Generate Code
↓
Setup Environment
↓
Configure Database
↓
Manage Secrets
↓
Deploy
↓
Configure Domain
↓
Share URL

Most of these steps have nothing to do with solving the user's problem.

---

# Our Goal

Replace the entire deployment workflow with:

Prompt
↓
Workspace Created
↓
Share URL

That's it.

---

# Core Principles

- AI First
- Zero Infrastructure Knowledge Required
- Share Like Google Docs
- One Click Deploy
- Secure By Default
- Every Workspace Is Isolated
- Bring Your Own Compute (Future)

---

# MVP

A user should be able to:

1. Create a workspace.
2. Ask AI to build an application.
3. Receive a live URL.
4. Share the URL.
5. Collaborate with teammates.
6. View logs.
7. Roll back to previous versions.

---

# High Level Architecture

                   Browser
                      │
                      ▼
                API Gateway
                      │
         ┌────────────┴────────────┐
         │                         │
         ▼                         ▼
    Authentication          Workspace Service
                                      │
                                      ▼
                              Runtime Manager
                                      │
                         ┌────────────┴────────────┐
                         ▼                         ▼
                    Docker Runtime           Version Manager
                         │
                         ▼
                 Running Workspace
                         │
         ┌───────────────┼────────────────┐
         ▼               ▼                ▼
     PostgreSQL       Object Storage     Logs

---

# Tech Stack

## Backend

- Go
- Chi
- PostgreSQL
- Redis
- SQLC
- Goose
- Docker SDK
- JWT
- slog

---

## Frontend

- Next.js
- React
- TailwindCSS
- TanStack Query
- Zustand

---

## Infrastructure

- Docker
- Docker Compose
- MinIO
- Traefik
- Prometheus
- Grafana

---

## AI

- OpenAI
- Claude
- Gemini
- MCP
- LangGraph (Future)

---

# Backend Modules

internal/

- auth
- workspace
- runtime
- deployment
- storage
- versioning
- secrets
- middleware
- config
- database
- handlers
- services
- repositories

---

# API Structure

/api/v1

## Authentication

POST /auth/register

POST /auth/login

POST /auth/refresh

---

## Workspace

GET /workspaces

POST /workspaces

GET /workspaces/:id

PATCH /workspaces/:id

DELETE /workspaces/:id

---

## Runtime

POST /runtime/start

POST /runtime/stop

GET /runtime/logs

GET /runtime/status

---

## Versioning

GET /versions

POST /versions

POST /versions/restore

---

# Development Roadmap

## Sprint 1

- HTTP Server
- Config Loader
- PostgreSQL
- Redis
- Health Endpoint
- Logging
- Docker Compose
- Migrations

---

## Sprint 2

- Authentication
- Users
- Organizations
- JWT
- Middleware

---

## Sprint 3

- Workspace CRUD
- Versioning
- Secrets
- Object Storage

---

## Sprint 4

- Docker Runtime
- Create Containers
- Stop Containers
- Delete Containers
- Live URLs

---

## Sprint 5

- AI Agent
- Prompt → Project
- Code Generation
- File Editing

---

## Sprint 6

- Reverse Proxy
- Workspace Domains
- HTTPS
- Live Logs

---

# Engineering Principles

- Modular Monolith First
- Microservices Only When Necessary
- Clean Architecture
- Dependency Injection
- Explicit Error Handling
- Infrastructure as Code
- Testable Components
- Small Focused Packages

---

# Folder Structure

workspace-cloud/

cmd/
    api/

internal/
    auth/
    workspace/
    runtime/
    deployment/
    storage/
    secrets/
    versioning/
    middleware/
    handlers/
    services/
    repositories/
    database/
    config/

pkg/

migrations/

docker/

scripts/

docs/

---

# Long-Term Vision

Workspace Cloud becomes the operating system for AI-generated software.

Instead of developers thinking about:

- Servers
- Containers
- Databases
- Networking
- Deployments
- Secrets
- Reverse Proxies

They simply describe the problem.

Workspace Cloud handles everything else.

---

# Phase 2 (Future)

Bring Your Own Compute

Deploy workspaces to:

- AWS
- Azure
- GCP
- Raspberry Pi
- Old Laptop
- Home Server
- NAS
- Kubernetes
- Old Android Phone

The runtime becomes portable.

Users own their compute.

---

# Success Metric

A user can:

1. Open Workspace Cloud.
2. Type:
   > Build me an expense tracker.
3. Wait under one minute.
4. Receive a live application.
5. Share it with a teammate instantly.

If this experience feels as effortless as sharing a Google Doc, we've achieved the mission.