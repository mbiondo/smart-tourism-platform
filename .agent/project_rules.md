# Project Rules: Smart Tourism Platform

This file defines the strict rules for the workspace and the behavior of AI agents working on this project.

## 1. General Principles
- **Transparency:** All architectural decisions must be documented in `architecture_spec.md`.
- **Modularity:** Every service must be independent and follow the Hexagonal Architecture pattern.
- **Interoperability:** Use industry standards (FIWARE, NGSI-LD, Schema.org) for all public data entities.

## 2. Coding Standards (Go)
- **Folder Structure:** Strictly follow the pattern: `/cmd`, `/internal`, `/pkg`.
- **Dependencies:** Use `go mod` for dependency management. Prefer standard libraries where possible.
- **Error Handling:** Check errors immediately; avoid blank identifiers for errors.
- **Documentation:** Use comments for public functions and types following Go conventions.

## 3. Database & Multi-Tenancy
- **PostgreSQL:** No hardcoded schema names. Use a schema-per-tenant strategy controlled by middleware.
- **Migrations:** All database changes must be scripted (e.g., using `golang-migrate`).
- **Shared Data:** Use the `system` schema for global platform configuration.

## 4. Agent Behavior
- **Task Tracking:** Always update `task.md` before starting a new step.
- **Verification:** Every code change must include a verification step (Automated or Manual).
- **Style:** Maintain a professional and helpful communication style. Avoid placeholders; generate real assets/code.
- **Context:** Always check existing documentation in the `brain` folder before proposing changes.

## 5. Technology Skills
Refer to the `skills/` directory for specific guides on:
- Go Microservices
- Multi-tenant Database Management
- Smart Tourism Data Modeling
- BFF/Frontend Integration
