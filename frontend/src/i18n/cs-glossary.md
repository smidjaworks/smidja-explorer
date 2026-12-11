# Czech glossary

The terms of `cs.ts`, so every screen says the same thing in the same words. A term not listed here takes the word the nearest listed term suggests, or the one Windows uses in Czech.

## Voice

- **Buttons, menu items, switches**: the infinitive (`Otevřít`, `Uložit`, `Přesunout do koše`, `Zobrazit skryté`).
- **Instructions and questions to the user**: the polite plural (`Zadejte cestu ke složce`, `Chcete soubor přesunout?`).
- **Headings and labels**: a noun or a noun phrase (`Nastavení`, `Velikost`, `Kam hledat`).
- **States and reports of what happened**: the passive or a noun phrase, neuter where there is no subject (`Otevřeno: {path}`, `Hotovo`, `Pozastaveno: {why}`).
- **Sentence case** as in English; names in quotes take Czech quotes: „{name}“.
- **A value set in a sentence is never declined.** Put it after a colon, after a noun that carries the case (`štítek {tag}`, `složka {folder}`, `ve složce {folder}`), or in quotes. A translated phrase set in another message (`{why}`, `{kind}`, `{group}`) follows a colon or a noun the same way.
- Names of keys stay as Windows writes them on a Czech keyboard: Ctrl, Shift, Alt, Enter, Esc, Tab, Delete; Space is `Mezerník`, arrows `Šipka nahoru` and so on.
- Product and format names stay: JPEG, PNG, CUDA, cuDNN, ONNX Runtime, SigLIP, MCP, GPU, CPU, SQLite, Windows.

## Plural forms

`Intl.PluralRules("cs")` has four: `one` (1), `few` (2 to 4), `many` (a fraction: 1,5) and `other` (0, 5 and more). Every counted message has all four.

| Form    | Noun                | Verb            | Example                      |
| ------- | ------------------- | --------------- | ---------------------------- |
| `one`   | nominative singular | singular        | `{count} soubor se shoduje`  |
| `few`   | nominative plural   | plural          | `{count} soubory se shodují` |
| `many`  | genitive singular   | neuter singular | `{count} souboru se shoduje` |
| `other` | genitive plural     | neuter singular | `{count} souborů se shoduje` |

Past tense: `byl přesunut` / `byly přesunuty` / `bylo přesunuto` / `bylo přesunuto`.

## Terms

| English                        | Czech                                  | Notes                                                                                                                      |
| ------------------------------ | -------------------------------------- | -------------------------------------------------------------------------------------------------------------------------- |
| library                        | knihovna                               |                                                                                                                            |
| library folder                 | složka knihovny                        |                                                                                                                            |
| folder, subfolder              | složka, podsložka                      |                                                                                                                            |
| file                           | soubor                                 |                                                                                                                            |
| image, picture                 | obrázek                                |                                                                                                                            |
| video                          | video                                  |                                                                                                                            |
| tile, thumbnail                | dlaždice, náhled                       |                                                                                                                            |
| tag (noun), to tag             | štítek, označit štítkem                | tags: štítky; tagged: se štítkem                                                                                           |
| tag kind                       | druh štítku                            | general obecný, character postava, series série, artist autor, person osoba, medium médium, subject námět, meta meta       |
| medium (of a picture)          | médium                                 | the media: média; photo fotografie, art umění, AI-generated vytvořeno AI, screenshot snímek obrazovky                      |
| subject                        | námět                                  |                                                                                                                            |
| other name, alias              | jiný název                             | alias: alias (in the search syntax only)                                                                                   |
| tag manager                    | správce štítků                         |                                                                                                                            |
| People (the page of faces)     | Lidé                                   | never Osoby, the tag kind; a face drawn on a picture is obličej; Named (people with a name) Pojmenovaní                   |
| tagger                         | štítkovací model                       | the photo tagger: štítkovací model fotografií                                                                              |
| suggestion, suggested          | návrh, navrženo                        |                                                                                                                            |
| confirm, confirmed             | potvrdit, potvrzeno                    |                                                                                                                            |
| reject, rejected               | odmítnout, odmítnuto                   |                                                                                                                            |
| Not sure                       | Nejisté                                |                                                                                                                            |
| review (screen, noun)          | kontrola                               | to review: zkontrolovat; a review item: položka ke kontrole                                                                |
| conflict                       | rozpor                                 |                                                                                                                            |
| new name                       | nový název                             |                                                                                                                            |
| answer (the owner's)           | odpověď                                |                                                                                                                            |
| viewer                         | prohlížeč                              |                                                                                                                            |
| look-alike, look-alike group   | podobné, skupina podobných             | Look-alikes (screen): Podobné obrázky                                                                                      |
| duplicate, exact, near         | duplikát, přesný, téměř shodný         |                                                                                                                            |
| find similar                   | najít podobné                          |                                                                                                                            |
| queue                          | fronta                                 |                                                                                                                            |
| the Queue's pill               | ukazatel práce                         | the pill by the tabs that says what the background work does; never "odznak" or "štítek". The mouse pointer: ukazatel myši |
| background work                | práce na pozadí                        |                                                                                                                            |
| job                            | úloha                                  |                                                                                                                            |
| run now                        | spustit hned                           |                                                                                                                            |
| held, hold                     | pozastaveno, pozastavit                | why work waits                                                                                                             |
| stopped, stop                  | zastaveno, zastavit                    |                                                                                                                            |
| pause, resume                  | pozastavit, pokračovat                 |                                                                                                                            |
| worker (image engine)          | obrazový modul                         | the About screen keeps "pracovní proces", its technical name                                                               |
| model, image model, text model | model, obrazový model, textový model   |                                                                                                                            |
| GPU pack                       | balíček GPU                            |                                                                                                                            |
| server, model server           | server, modelový server                |                                                                                                                            |
| role (of a model)              | role                                   |                                                                                                                            |
| download                       | stáhnout, stahování                    |                                                                                                                            |
| description, caption           | popis                                  | a describer model: popisovací model                                                                                        |
| search, search by meaning      | hledat, hledání podle významu          |                                                                                                                            |
| sidecar (file)                 | doprovodný soubor                      |                                                                                                                            |
| source                         | zdroj                                  |                                                                                                                            |
| site                           | web                                    | sites: weby                                                                                                                |
| post                           | příspěvek                              |                                                                                                                            |
| batch                          | dávka                                  | a batch's label: popisek dávky                                                                                             |
| sequence, step                 | sekvence, krok                         | the roles of a step: skica, linie, základní barvy, stínování, finální                                                      |
| collection                     | kolekce                                |                                                                                                                            |
| saved view                     | uložené zobrazení                      |                                                                                                                            |
| pin, pinned                    | připnout, připnuté                     |                                                                                                                            |
| To sort out                    | K roztřídění                           |                                                                                                                            |
| palette, colour                | paleta, barva                          |                                                                                                                            |
| stand-in (image)               | zástupný obrázek                       |                                                                                                                            |
| metadata                       | metadata                               |                                                                                                                            |
| import, export                 | import, export; importovat, exportovat |                                                                                                                            |
| copy, move                     | kopírovat, přesunout                   |                                                                                                                            |
| clash (name already there)     | kolize                                 |                                                                                                                            |
| rename                         | přejmenovat                            |                                                                                                                            |
| recycle bin                    | koš                                    | move to the recycle bin: přesunout do koše                                                                                 |
| undo, redo                     | vrátit zpět, znovu                     | never "zpět" alone, which is Back; the undo history: historie změn                                                         |
| file log                       | protokol souborů                       |                                                                                                                            |
| assistant                      | asistent                               |                                                                                                                            |
| privacy                        | soukromí                               |                                                                                                                            |
| settings                       | nastavení                              |                                                                                                                            |
| data folder                    | datová složka                          |                                                                                                                            |
| storage                        | úložiště                               |                                                                                                                            |
| tray                           | oznamovací oblast                      | as Windows names it                                                                                                        |
| sidebar                        | postranní panel                        |                                                                                                                            |
| tab                            | karta                                  |                                                                                                                            |
| toast                          | oznámení                               |                                                                                                                            |
