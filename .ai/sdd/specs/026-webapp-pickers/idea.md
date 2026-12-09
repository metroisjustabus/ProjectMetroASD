# Idea - Web App: own dropdown, date and time pickers; stop picker by line

## Problem

The Web App uses the browser's native `<select>`, `<input type="date">` and `<input type="time">`.
They look different on every browser and phone and do not follow `design/` (AGENTS.md §9.6). The
stop choice in the trip finder is one long list of every stop, and it is hard to find a stop.

## Request (João Canais, 2026-12-09)

"quero tambem que faças um componente de dropdown e tambem o de horas e caendario, nao gosto do
nativo, assim na escolhe de paragens escolhe primeiro a linha e depois abre as paragens da linha, a
linha em construção nao metas disponivel, abre um novo pr com isto"

Scope chosen by the member: every native picker in `develop` ("Todos no develop").

## Native pickers in develop

| Screen | Field | Today |
|---|---|---|
| Trip finder (Home) | From, To | `<select>` of every stop |
| Trip finder (Home) | Date, Leave at | `type="date"`, `type="time"` |
| Network (stop details) | Service date | `<select>` |
| Staff inspection | Search by; Trip for occupancy | `<select>` |

The Alerts page of #102 (not in develop yet) also uses `<select>`; it moves to the new component in
that PR or in a follow-up, once both are merged.
