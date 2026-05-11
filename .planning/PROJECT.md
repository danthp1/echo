# Reddit Clone — Midcentury Editorial

## What This Is

Ein vollständiger Reddit-Klon mit Midcentury-Editorial-Ästhetik (Print-Magazin-Feeling der 50er/60er Jahre — Spalten, Typografie, Whitespace wie TIME oder Life Magazine). Das Projekt dient als Portfolio-Vorlage und zeigt eine produktionsreife Microservice-Architektur auf Kubernetes mit lokaler Docker-Entwicklungsumgebung. Alle Komponenten sind Free Open Source Software und horizontal skalierbar.

## Core Value

Eine vollständig funktionsfähige Reddit-Alternative die lokal per Docker demonstriert und auf Kubernetes deployed werden kann — mit einem unverwechselbaren Midcentury-Print-Look der es von jedem anderen Klon unterscheidet.

## Requirements

### Validated

- [x] Alle Services laufen lokal via Docker Compose — Validated in Phase 1: Infrastructure Foundation
- [x] Kubernetes-Manifeste für späteres Cloud-Deployment vorhanden (namespace skeleton) — Validated in Phase 1: Infrastructure Foundation
- [x] User kann sich registrieren, einloggen und ausloggen (Email/Password) — Validated in Phase 2: Auth Service

### Active

- [ ] User kann Communities (Subreddits) erstellen und beitreten
- [ ] User kann Communities (Subreddits) erstellen und beitreten
- [ ] User kann Posts in Communities erstellen (Text, Link, Bild)
- [ ] User kann Posts upvoten und downvoten
- [ ] User kann verschachtelte Kommentare zu Posts schreiben
- [ ] User kann Kommentare upvoten und downvoten
- [ ] User kann Posts und Communities durchsuchen (Fulltext-Search)
- [x] User kann Direktnachrichten an andere User schicken — Validated in Phase 6: Messaging Service + Notifications
- [ ] User hat ein Profil mit Post- und Kommentar-History
- [ ] Frontend hat Midcentury-Editorial-Look (Spalten, Serif-Fonts, Magazine-Feeling)
- [ ] Alle Services laufen lokal via Docker Compose
- [ ] Kubernetes-Manifeste für späteres Cloud-Deployment vorhanden
- [ ] Jeder Microservice ist unabhängig deploybar und skalierbar

### Out of Scope

- Video-Uploads — zu komplex für Portfolio-Scope, S3/CDN-Infrastruktur nötig
- Awards/Coins — Reddit-spezifisches Monetarisierungsfeature, kein Mehrwert für Demo
- Live-Chat/Streaming — erfordert eigene Echtzeit-Infrastruktur
- Mobile Native Apps — Portfolio-Fokus liegt auf der Architektur, nicht den Plattformen
- Ads/Promoted Content — kein Business-Modell nötig für Portfolio

## Context

- Greenfield-Projekt, keine bestehende Codebasis
- Portfolio-Fokus: Der Code soll lesbar, gut dokumentiert und erklärbar sein
- Microservice-Architektur zeigt Kompetenz in verteilten Systemen
- Lokale Entwicklung via Docker Compose — keine Cloud-Abhängigkeit zum Entwickeln
- Kubernetes-Manifeste für späteres Deployment auf einem eigenen Cluster
- Midcentury Editorial Design als Differenzierungsmerkmal gegenüber anderen Reddit-Klonen
- Free and Open Source Stack: keine proprietären Services, alles selbst hostbar

## Constraints

- **Architecture**: Microservices (feature-based split) — Kubernetes-ready, jeder Service eine eigene Verantwortlichkeit
- **Infrastructure**: Docker Compose lokal, Kubernetes für Produktion — beide Setups müssen funktionieren
- **Tech**: Ausschließlich FOSS-Komponenten — keine proprietären Managed Services
- **Design**: Midcentury Editorial — konsequent durchgehalten, kein Stilbruch
- **Scale**: Horizontal skalierbar — Services dürfen keinen lokalen State halten

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| Go für Backend-Services | Performant, leichtgewichtig für Container, starke Stdlib für HTTP/gRPC, beliebt in Kubernetes-Ökosystem | — Pending |
| React + Next.js für Frontend | SSR für SEO, großes Ökosystem, einfach in Kubernetes zu deployen | — Pending |
| PostgreSQL als primäre DB | FOSS, battle-tested, gut mit Go, Row-Level-Security für Multi-Tenancy | — Pending |
| Redis für Caching + Sessions | FOSS, standard für Session-Management, Pub/Sub für Messaging | — Pending |
| Elasticsearch für Search | FOSS (bis v7), Fulltext-Search für Posts/Communities | — Pending |
| gRPC zwischen Services | Type-safe, performant, Protobuf als Kontrakt — gut für Microservices | — Pending |
| Kafka für Async Events | FOSS, Event-Sourcing für Vote-Counts, Notification-Propagation | — Pending |
| Feature-basierter Service-Schnitt | Auth, Posts, Comments, Search, Messaging, Frontend — klare Grenzen, unabhängig deploybar | — Pending |

## Current Milestone: v1.1 Iterating on the UI

**Goal:** Overhaul the frontend to match the "Soft Precision / Editorial Echo" design system and implement four missing feature UIs.

**Target features:**
- Design system rework — replace current tokens with Soft Precision palette (Electric Blue `#0024c1`, Playfair Display + Hanken Grotesk, 16px radius, hairline borders, off-white `#fbf9f8` background)
- Home feed — editorial magazine layout with featured post, trending sidebar, curated signals section
- Community page — header with banner, member count, Join button, post list, About sidebar
- Auth pages — login/register rebuilt to mock (card layout, "Editorial Echo" branding)
- User profile page — cover photo, karma stats, Posts/Comments/Saved tabs, post grid
- Messaging inbox — conversation list + chat view with real-time display
- Post + comment flow — post detail page with threaded comments and voting interactions

**Design reference:** `UI mocks/` — 6 screen mocks + `soft_precision/DESIGN.md` token spec. Mock is design direction, not pixel-perfect spec.

## Evolution

This document evolves at phase transitions and milestone boundaries.

**After each phase transition** (via `/gsd-transition`):
1. Requirements invalidated? → Move to Out of Scope with reason
2. Requirements validated? → Move to Validated with phase reference
3. New requirements emerged? → Add to Active
4. Decisions to log? → Add to Key Decisions
5. "What This Is" still accurate? → Update if drifted

**After each milestone** (via `/gsd-complete-milestone`):
1. Full review of all sections
2. Core Value check — still the right priority?
3. Audit Out of Scope — reasons still valid?
4. Update Context with current state

---
*Last updated: 2026-05-11 — Milestone v1.1 started: Iterating on the UI (design system overhaul + missing feature UIs)*
