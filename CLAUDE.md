# BindX

## Project Overview

BindX is a modern control plane for BIND9.

The goal is not to replace BIND9, but to provide a complete management, observability, and automation platform around it.

BindX should allow administrators to manage DNS infrastructure through a modern web interface and API while continuing to use BIND9 as the DNS engine.

Target users include:

- Homelab operators
- System administrators
- MSPs and hosting providers
- Enterprise DNS teams

---

# Core Principles

## BIND9 First

BindX is built specifically for BIND9.

The platform should leverage existing BIND9 capabilities instead of reimplementing DNS functionality.

Examples:

- RNDC integration
- named-checkconf integration
- named-checkzone integration
- DNSSEC support
- Views
- ACLs
- RPZ
- Catalog Zones
- DoH / DoT configuration

---

## Database Is The Source Of Truth

Configuration files are generated artifacts.

The database is always the authoritative source.

Flow:

Database → Config Generation → Validation → Deployment

Never edit generated configuration files manually.

---

## Safe By Default

All configuration changes must be validated before deployment.

Deployment pipeline:

1. Generate configuration
2. Validate configuration
3. Validate affected zones
4. Deploy
5. Reload BIND9

Failed validation must never impact production DNS.

---

## Auditability

Every change must be traceable.

Store:

- User
- Timestamp
- Action
- Previous value
- New value

Future rollback support should be possible.

---

## API First

All functionality exposed through the UI must also be available through the API.

The web UI is a client of the same API.

---

# Technical Stack

## Backend

Language: Go

Responsibilities:

- API server
- Authentication
- Authorization
- Configuration generation
- Deployment orchestration
- Metrics aggregation
- Audit logging

I/O validation: https://github.com/Oudwins/zog (Go with Zod inspired simple schema validation)

---

## Frontend

Framework: SvelteKit
UI: shadcn-svelte

Responsibilities:

- Administration UI
- Metrics dashboards
- Zone management
- Configuration management

---

## Database

Primary database:

SQLite

Make it easy to be able to switch db's with a config file

---

## API

golang fiber preferred.

Design API around resources rather than BIND configuration syntax.

Example:

Zone
Record
View
ACL
Forwarder
DNSSEC Policy
Metric from BIND9

instead of exposing raw configuration structures.

---

# Major Features

## Zone Management

Support:

- Master zones
- Slave zones
- Forward zones
- Stub zones

Operations:

- Create
- Edit
- Delete
- Import
- Export
- Clone

---

## Record Management

Support common record types:

- A
- AAAA
- CNAME
- MX
- TXT
- NS
- SRV
- PTR
- CAA
- TLSA

Future support should be extensible.

---

## Views

Views are first-class resources.

Support:

- Internal views
- External views
- Client matching
- ACL integration

---

## ACL Management

Allow creation and reuse of ACLs.

Examples:

- Internal Networks
- Branch Offices
- Monitoring Systems

---

## RNDC Integration

Expose common operations:

- Reload
- Reconfig
- Status
- Flush
- Freeze
- Thaw
- Sync

---

## DNSSEC

Future goal:

- Enable DNSSEC
- Key generation
- Key rotation
- DS management
- Status monitoring

---

## Metrics & Observability

Inspired by Technitium DNS.

Metrics should include:

### Query Metrics

- Queries per second
- Query types
- Response codes
- Cache hit ratio
- Top domains
- Top clients

### Server Metrics

- Memory usage
- CPU usage
- BIND status
- Zone count
- View count

### Security Metrics

- NXDOMAIN spikes
- Query floods
- Blocked queries
- Suspicious activity

---

## Dashboard

Main dashboard should provide:

- Server health
- DNS activity
- Recent deployments
- Recent changes
- Alerts

---

# Architecture

## Core Modules

### Authentication

User management and login.

### Authorization

Role-based access control.

### Zones

Zone lifecycle management.

### Records

DNS record management.

### Views

BIND view management.

### ACLs

ACL management.

### Deployment

Configuration generation and deployment.

### Metrics

Collection and aggregation.

### Audit

Change tracking.

---

# Deployment Model

Initial target:

Single BindX instance managing a single BIND9 server.

Future target:

Control Plane

- BindX

Managed Nodes

- DNS Node A
- DNS Node B
- DNS Node C

Design architecture with future multi-node support in mind.

---

# MVP Scope

Version 0.1

Must include:

- Authentication
- Zone management
- Record management
- Configuration generation
- Validation
- Deployment
- RNDC operations
- Basic dashboard
- Audit log

Must NOT include:

- Multi-node management
- DNSSEC automation
- RPZ management
- Catalog Zones
- HA clustering

Focus on delivering a stable DNS control plane before advanced features.

---

# Coding Guidelines

- Prefer simplicity over abstraction.
- Avoid premature optimization.
- Keep modules loosely coupled.
- Keep BIND-specific logic isolated.
- Design interfaces for future provider support.
- Write tests for configuration generation.
- Treat validation failures as first-class errors.
- Favor explicitness over magic.

---

# Vision

BindX should become the easiest way to operate BIND9 at scale.

The long-term goal is to provide a modern DNS management experience comparable to contemporary infrastructure platforms while retaining the reliability and flexibility of BIND9.