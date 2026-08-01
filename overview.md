
## Architectural authority

The system has one authoritative backend.

* Vite, React, and TypeScript present data and collect user intent.
* Go owns all business rules, validation, authentication, persistence, scheduling, state transitions, money calculations, invoice numbering, audit events, and rendering orchestration.
* The frontend must not reproduce authoritative financial or invoice rules.
* The browser communicates with the Go service through a versioned JSON HTTP API.
* LuaLaTeX renders invoices from frozen structured snapshot data.

Never move business authority into the frontend for convenience.

The frontend may calculate temporary display values for responsiveness, but those values are never authoritative. The Go backend must validate and calculate every consequential result again before storing or issuing anything.

## Frontend boundaries

Use Vite with React and TypeScript.

The frontend owns:

* navigation;
* forms;
* tables;
* charts;
* validation feedback;
* PDF preview presentation;
* confirmation screens;
* accessible interaction behavior.

The frontend does not own:

* invoice totals;
* tax calculations;
* billing-identity resolution;
* remittance policy;
* invoice numbering;
* invoice lifecycle transitions;
* schedule advancement;
* payment state;
* overdue state;
* durable persistence decisions.

Prefer a small generated or hand-maintained typed API client. Do not introduce a frontend framework inside the frontend.

## Go backend structure

Keep the Go service conventional and easy to navigate.

Prefer packages organized around business domains rather than technical novelty:

```text
internal/
  billingidentity/
  client/
  project/
  invoice/
  payment/
  schedule/
  reporting/
  rendering/
  audit/
  auth/
  storage/
  httpapi/
```

Each domain should keep its rules close together.

HTTP handlers should:

1. decode input;
2. authenticate and authorize;
3. call a domain service;
4. translate domain errors into API responses.

HTTP handlers must not contain financial rules or persistence choreography.

Domain services should coordinate:

* validation;
* state transitions;
* repository operations;
* transactions;
* rendering;
* checkpoints or durable commits.

Repositories should expose business-oriented operations rather than leaking raw database behavior throughout the codebase.

Avoid elaborate dependency-injection frameworks. Explicit constructors and ordinary interfaces are sufficient.

## Go implementation guidance

Write plain Go.

Prefer:

* concrete structs;
* small interfaces defined by their consumers;
* explicit error values or typed domain errors;
* straightforward transaction boundaries;
* standard-library HTTP where practical;
* deterministic functions for money, dates, and policy resolution;
* table-driven tests;
* explicit enum validation;
* context propagation for requests and bounded operations.

Avoid:

* reflection-heavy frameworks;
* generic repository frameworks;
* magical struct-tag behavior for business rules;
* deeply layered “clean architecture” ceremony;
* interfaces with only speculative consumers;
* channels where synchronous control flow is clearer;
* goroutines without explicit ownership and shutdown behavior.

Concurrency must be introduced only where it solves a demonstrated requirement.

Invoice-number allocation, schedule scans, and persistence operations must remain correct under concurrent requests. Use database transactions, locking, or another explicit serialization mechanism. Do not rely on process timing.

## Vite implementation guidance

Keep the frontend predictable.

Prefer:

* React Router or one similarly small routing solution;
* ordinary forms with explicit schemas;
* query caching only where it clearly improves the interface;
* domain-named components;
* server-returned authoritative totals;
* visible loading, failure, and retry states;
* accessible native controls before custom widgets.

Avoid:

* duplicating backend domain models into a second business-rule system;
* global state for ordinary server data;
* optimistic updates for issuance, payments, voiding, or other financial mutations;
* hidden automatic submission;
* abstractions that obscure which API request a screen performs.

Consequential actions must display what will happen before the request is sent.
