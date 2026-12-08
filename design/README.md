# Web app design (preview)

`index.html` is the visual design for the web app (spec `008-webapp-design-system`, issue #48).
It is a single static page: open it directly in a browser (internet is only needed for the
Parkinsans font, from Google Fonts). It is not production code and is not part of the `web/` build.

Every page built in a frontend task must follow this visual language:

| Token | Value | Use |
|---|---|---|
| Yellow | `#FAC85A` | brand colour: primary buttons, logo, tickets, bus |
| Navy | `#191428` | text, navbar, footer, departures board |
| Background / surface | `#F7F6F2` / `#FFFFFF` | page background / cards |
| Secondary text | `#625D72` | captions, descriptions |
| Borders | `#E6E3EC` | dividers and borders |
| L1 / L2 / L3 / L4 | `#1F5FAD` / `#D7262E` / `#5FA334` / `#8C8C8C` | only on lines, symbols and maps (`docs/seed/01-rede-paragens-linhas.md`) |
| States | ok `#137A43` · warning `#9A5700` · error `#B3261E` | always with text, never colour alone |

- Font: **Parkinsans** (headings 600, body 400, buttons and menus 500).
- Sizes: body text 16 px, section headings up to 36 px, main heading up to 52 px.
- Corners: cards 16 px, pill-shaped buttons.
- Contrast checked (WCAG AA): navy on yellow 11.5:1, navy on white 17.9:1,
  secondary text on white 6.3:1.

Folder at the repository root (`design/`), outside the `web/` build and the Docker image.

Online preview (private until shared): https://claude.ai/artifact/4otfJh6zqSH3mjqLb2aSZs
