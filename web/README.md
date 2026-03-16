# Web Presentation Layer

The web layer is divided into two specialized frameworks to balance performance (SEO) and interactivity.

## 1. Astro (Public-Facing Pages)
- **Role:** High-performance, SEO-optimized landing pages, destination guides, and attraction catalogs.
- **Key Features:** 
    - **Islands Architecture:** React/Preact components only where interactive (e.g., search filters).
    - **SEO:** Automatic Schema.org/JSON-LD injection for tourism assets.
    - **Tenancy:** Subdomain/Domain-based tenant resolution at build or request time.

## 2. Next.js (Management & Booking)
- **Role:** Interactive dashboards for tenant owners, booking management for travelers, and admin panels.
- **Key Features:**
    - **App Router:** Using Server Components to fetch data via the BFF.
    - **Auth:** Client-side session management integrated with the Auth service.
    - **Zustand:** Global state management for complex booking flows.

## Styling & Design
- **Vanilla CSS / CSS Modules:** Optimized for performance and design fidelity.
- **Design System:** Shared components (Buttons, Cards, Modals) with white-label support (CSS Variables).
- **Aesthetics:** Vibrant, premium feel with glassmorphism and smooth micro-animations.

## Integration
- **BFF:** All data is fetched through the GraphQL BFF.
- **White-Labeling:** CSS variables are injected based on the Tenant Manager's `theme_config`.
