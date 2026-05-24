# Reddit Clone — Midcentury Editorial

**Ein produktionsreifer Reddit-Klon als Showcase für Microservice-Architektur**

Dieses Projekt ist ein vollständiger Reddit-Klon, der von Grund auf mit einer modernen Microservice-Architektur gebaut wurde — deploybar lokal via Docker Compose und in der Produktion auf Kubernetes. Was es von anderen Klonen unterscheidet: ein konsequentes **Midcentury-Editorial-Design** im Stil der Printmagazine der 50er/60er Jahre (TIME, Life Magazine) — Spalten, Serif-Typografie, viel Whitespace, ein unverwechselbarer Look.

Das Projekt dient als Demonstration, dass ich verteilte Systeme nicht nur verstehe, sondern vollständig implementieren kann: von der Datenbankschicht über asynchrone Event-Pipelines bis zum SSR-Frontend.

---

## Architektur

Die Anwendung ist in **feature-basierte Microservices** aufgeteilt, die jeweils eine klar abgegrenzte Verantwortlichkeit haben und unabhängig voneinander deployed und skaliert werden können:

| Service | Verantwortlichkeit |
|---|---|
| **Auth Service** | Registrierung, Login, JWT-Lifecycle, Refresh-Tokens |
| **Posts Service** | Communities, Posts, Voting, Feed-Ranking (Hot/New/Top) |
| **Comments Service** | Verschachtelte Kommentare (recursive CTE), Karma |
| **Messaging Service** | Direktnachrichten, Inbox, Unread-Counters |
| **Search Service** | Elasticsearch Full-Text-Search, Community-Autocomplete |
| **Frontend (Next.js)** | SSR-Frontend mit BFF-Proxy-Pattern, HttpOnly-Cookie-Auth |

Die Services kommunizieren intern über **gRPC** mit Protobuf-Contracts — typesafe, schnell, und durch `buf generate` versioniert. Nach außen übersetzt **grpc-gateway** die gRPC-Calls automatisch in REST/JSON, ohne dass eigene HTTP-Handler geschrieben werden müssen.

```mermaid
graph TB
    Browser["🌐 Browser"]
    Traefik["⚡ Traefik\nAPI Gateway + JWT Middleware"]

    subgraph Frontend["Frontend"]
        Next["Next.js 16\nApp Router / SSR"]
    end

    subgraph Services["Backend Microservices (Go + gRPC)"]
        Auth["Auth Service\nJWT · Redis Sessions"]
        Posts["Posts Service\nCommunities · Voting · Feed"]
        Comments["Comments Service\nThreaded Comments · Karma"]
        Messaging["Messaging Service\nDMs · Inbox"]
        Search["Search Service\nElasticsearch Full-Text"]
    end

    subgraph Datastores["Datastores"]
        PG_Auth[("PostgreSQL\nauth_db")]
        PG_Posts[("PostgreSQL\nposts_db")]
        PG_Comments[("PostgreSQL\ncomments_db")]
        PG_Msg[("PostgreSQL\nmessaging_db")]
        Redis[("Redis\nSessions · Cache")]
        ES[("Elasticsearch\nSearch Index")]
    end

    Kafka[["Apache Kafka\nEvent Streaming"]]

    Browser -->|"HTTPS"| Traefik
    Traefik -->|"REST/JSON"| Next
    Traefik -->|"REST/JSON → gRPC"| Auth
    Traefik -->|"REST/JSON → gRPC"| Posts
    Traefik -->|"REST/JSON → gRPC"| Comments
    Traefik -->|"REST/JSON → gRPC"| Messaging
    Traefik -->|"REST/JSON → gRPC"| Search

    Next -->|"gRPC"| Auth

    Auth --- PG_Auth
    Auth --- Redis
    Posts --- PG_Posts
    Comments --- PG_Comments
    Messaging --- PG_Msg
    Messaging --- Redis
    Search --- ES

    Posts -->|"post.created\nvote.cast"| Kafka
    Comments -->|"comment.created"| Kafka
    Kafka -->|"consume"| Search
```

---

## Infrastructure & Deployment

**Lokal** läuft die gesamte Plattform per `docker compose up` — ein einziger Befehl startet alle Komponenten mit Health-Checks. **Traefik** übernimmt als API-Gateway das Routing, JWT-Middleware-Validierung und TLS-Terminierung über Docker-Labels, ohne statische Konfigurationsdateien.

Für **Kubernetes** existieren vollständige Manifeste (StatefulSets, Deployments, Services, NetworkPolicies) sowie Helm-Integration für Traefik als IngressController mit `IngressRoute`-CRDs.

---

## Technologie-Stack — Entscheidungen und Begründungen

**Go** für alle Backend-Services: Statisch kompiliert zu minimalen Container-Images, erstklassige gRPC- und Kubernetes-Tooling-Integration, starke Stdlib-Concurrency. Das ist dieselbe Runtime, auf der Kubernetes, containerd und Traefik selbst laufen.

**Kafka 4.0 (KRaft-Modus)** für asynchrone Events: Post-Created-, Vote-Cast- und Comment-Created-Events werden produziert und vom Search-Service konsumiert, um den Elasticsearch-Index aktuell zu halten — ohne direkte Service-zu-Service-Abhängigkeiten. Kafka 4.0 läuft ohne Zookeeper (KRaft-nativ), was die Docker-Compose-Komplexität reduziert.

**PostgreSQL** pro Service im Database-per-Service-Pattern: Jeder Microservice hat seine eigene Datenbank-Instanz — keine geteilten Schemas, keine Kopplungen zwischen Services. Recursive CTEs für den Kommentarbaum (bis Tiefe 8 in einem einzigen Query), `hot_score` als vorab berechnete Datenbankkolumne (kein Full-Table-Scan bei Feed-Abfragen).

**Redis** für Sessions und Hot-Feed-Caching: Refresh-Tokens mit TTL, Sorted Sets für das Hot-Feed-Ranking, Unread-Counter für Messaging.

**Elasticsearch 8.19** (AGPL) für Volltextsuche: Kafka-Consumer halten den Index synchron mit Post- und Community-Events. Bewusste Entscheidung für v8.19 statt v9 wegen stabilerem Go-Client-Ecosystem.

**Next.js 16** mit App Router und React Server Components: Das BFF-Proxy-Pattern über Route Handlers injiziert den HttpOnly-Cookie-Auth-Header serverseitig — kein Token-Leakage in den Browser, SSR für SEO.

**Tailwind CSS v4** mit CSS-first-Konfiguration für das Midcentury-Design-System: `@tailwindcss/typography` für redaktionelle Prose-Styles, Playfair Display + Hanken Grotesk Typografie-Hierarchie, ein durchgängiges "Soft Precision / Editorial Echo"-Token-System.

---

## Was das Projekt zeigt

- **Distributed Systems Design**: Service-Grenzen ziehen, Bounded Contexts, Event-Driven Architecture mit Kafka
- **API-Design**: gRPC + Protobuf intern, grpc-gateway für REST-Exposition, keine handgeschriebenen HTTP-Adapter
- **Auth & Security**: JWT mit Refresh-Token-Rotation, HttpOnly-Cookies, Traefik JWT-Middleware als Gateway-Guard
- **Database Engineering**: Database-per-Service-Isolation, Migrations mit golang-migrate, Recursive CTEs, optimierte Feed-Indizes
- **Container-Native Development**: Docker Compose für lokale Entwicklung, Kubernetes-ready Manifeste für Production
- **Frontend Architecture**: SSR mit Next.js App Router, Server Components, BFF-Proxy ohne eigenen Middleware-Service
- **FOSS-only Stack**: Keine proprietären Managed Services — vollständig selbst hostbar
