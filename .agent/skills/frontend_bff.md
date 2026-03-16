# Skill: Frontend & BFF (Next.js, Astro, GraphQL)

This guide defines the interaction between the multiple frontends and the Go Backend-for-Frontend (BFF).

## 1. BFF Strategy (Go + GraphQL)
- **Aggregation:** The BFF is the ONLY entry point for frontends. It aggregates calls to multiple microservices.
- **Payload Optimization:** Tailor GraphQL types to exactly what the UI needs to reduce bandwidth.
- **Auth Proxy:** The BFF handles JWT validation and forwards tenant context to internal services.

## 2. Astro (High-Performance Public Pages)
- **Static Generation:** Use for Destination Guides, Attraction catalogs, and SEO landing pages.
- **Islands Architecture:** Add React/Preact components only where interactivity (like search filters) is needed.
- **Tenant Context:** Use middleware to resolve the tenant domain at build/request time.

## 3. Next.js (Interactive Dashboards)
- **App Router:** Use for Booking Management, Owner Dashboards, and Admin panels.
- **Server Components:** Fetch data via the BFF during server-side rendering.
- **Client State:** Use Zustand or React Context for complex flow state (e.g., multi-step booking).

## 4. Design System
- **Vanilla CSS / CSS Modules:** Preferred for maximum performance and design control.
- **Micro-animations:** Use Framer Motion or CSS Transitions for premium feel.
- **Responsive:** Mobile-first approach is mandatory for tourism users.

## 5. Deployment
- Frontends should be containerized or deployed to edge platforms (Vercel/Netlify).
- BFF must scale horizontally in the same cluster as the microservices.
