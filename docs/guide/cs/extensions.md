---
id: guide.extensions
title: Přidání rozšíření
chapter: Rozšíření
lead: Rozšíření je malý program, který máte u sebe a který aplikace volá v určených chvílích a vykresluje jeho panely. Najdete ho v části Objevovat nebo přidáte vlastní, zvolíte, co smí dostat, a odsouhlasíte příkaz, kterým se spouští.
version: 0.1.0
minutes: 6
screens: [boards 189, 190, 191, 201, 205, 206, 207, 225]
translatedFrom: 093fb785ff10b98f42c70dd9c07c6c7d074d5548f1839996cb43df135b358dff
---

# Přidání rozšíření

Rozšíření je váš vlastní nástroj v tomto počítači: malý program, skript nebo kontejner. Aplikace ho volá ve chvílích, pro které je udělaný, třeba když zvolíte některý z jeho příkazů, a co odpoví, vykreslí vlastními tlačítky, seznamy a obrázky. Jeho panely proto vypadají a chovají se jako zbytek aplikace. Do aplikace samotné se rozšíření nikdy nedostane; jen odpovídá, když se ho aplikace zeptá.

## Co rozšíření umí

```props
Příkaz: Položka v části Rozšíření v nabídce výběru nebo složky. Dokud pracuje, má svůj řádek ve frontě.
Panel: Co odpoví, například seznam obrázků s tlačítkem, aplikace vykreslí v dialogu, v prohlížeči, na vlastní kartě nebo v Nastavení.
Obrázky: Náhledy souborů ve formátu, který aplikace nečte.
Štítky: Štítky, které přidá nebo odebere, jako jeden krok, který lze vrátit zpět.
Události: Může dostávat zprávy o změnách souborů a štítků, aby si udržovalo něco vlastního aktuální.
```

Některé věci se nenabízejí nikdy, ať dovolíte cokoli: přesouvání, kopírování, přejmenování nebo mazání vašich souborů, změny nastavení a vracení změn zpět za vás.

## Najděte rozšíření v části Objevovat

**Objevovat** na kartě **Rozšíření** uvádí rozšíření, která vydali jiní. Seznamy pocházejí ze zdrojů a aplikace žádný z nich nečte, dokud to nepovolíte.

1. Otevřete **Rozšíření** a zvolte **Objevovat**.
2. Zapněte **Připojovat se k tržišti**.
3. Otevřete rozšíření a přečtěte si, co dělá, o co žádá a kdo ho podepsal.
4. Stiskněte **Instalovat**. Aplikace balíček stáhne, ověří a otevře jeho přehled; dokud tam nesouhlasíte, nic se nenainstaluje.

Pokud stránka říká **Jeho ID už je obsazené**, máte už rozšíření jiného vydavatele se stejným ID. Nainstalované může být jen jedno, takže to první nejdřív odeberte.

**Zdroje** v **Nastavení** › **Rozšíření** ukazují každý zdroj a jestli ho lze číst. Zdroj, kterému důvěřujete, přidáte takto: stiskněte **Přidat zdroj…**, zadejte jeho adresu a veřejný klíč vydavatele a stiskněte **Ověřit klíč**. Než stisknete **Přidat zdroj**, porovnejte klíč s tím, který vydavatel uvádí na vlastní stránce.

> **Note**
> Ze dvou vestavěných zdrojů je otevřený smidja explorer extensions, smidja marketplace zatím ne. Přidat můžete i vlastní zdroj, nebo rozšíření ze souboru, jak je popsáno níže.

## Přidejte vlastní

1. Otevřete **Rozšíření**: z nabídky **Nástroje**, z části **Rozšíření** v postranním panelu, nebo klávesami <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>X</kbd>. Otevře se jako samostatná karta.
2. V části **Nainstalovaná** stiskněte **Přidat** a zvolte, jak jste rozšíření získali; **Přidat ze souboru…** dole ve sloupci karty vede rovnou k souboru.
3. Stiskněte **Vybrat…** a vyberte soubor nebo složku ve vlastním dialogu Windows, nebo napište či vložte celou cestu k nim, případně adresu. Pak stiskněte **Zkontrolovat**.
4. Přečtěte si přehled a stiskněte **Nainstalovat**.

```props
Ze souboru…: Soubor .smidja-extension. Aplikace ho zkontroluje a rozbalí do datové složky.
Ze složky…: Složka se souborem extension.json, která zůstane, kde je. Hodí se, když rozšíření píšete.
Podle adresy…: Nástroj, který spouštíte sami, ve WSL, v Dockeru nebo jako službu, na adrese v tomto počítači: 127.0.0.1, ::1 nebo localhost, s portem.
```

Soubor .smidja-extension nebo složku rozšíření můžete také přetáhnout z Průzkumníka souborů do okna, na kterékoli kartě: okno ukáže **Přidat rozšíření**, a když je pustíte, otevře se karta **Rozšíření** s jeho přehledem. Nad složkou knihovny ho složka vezme jako každý jiný soubor. Dvojím kliknutím se soubor .smidja-extension v aplikaci neotevře.

Zatímco čtete přehled, nic neběží. Ukazuje název rozšíření, co o sobě říká, že dělá, služby, které podle svých slov kontaktuje, oprávnění, o která žádá, a příkaz, kterým by se spustilo. Zaškrtněte **Po instalaci zapnout**, chcete-li ho mít zapnuté hned; po stisknutí **Zrušit** se nic nepřidá.

> **Caution: rozšíření běží pod vaším účtem**
> Je to program ve vašem počítači jako každý jiný, který nainstalujete. Přidávejte jen ta, kterým důvěřujete. Co samo posílá na internet, aplikace nevidí.

## Zvolte, co dostane

Každé oprávnění, o které rozšíření žádá, je v přehledu zaškrtávací políčko. Zrušte zaškrtnutí u toho, co dát nechcete: rozšíření pak dostane méně, nebo se jeho změna odmítne. Později to můžete změnit na jeho stránce a změna platí od jeho příštího volání.

```props
Údaje o souboru: Název, umístění ve složce knihovny, velikost, data, šířka, výška a štítky. Dostane je vždy.
MD5 a zdroje: MD5 souboru a odkud pochází: web, příspěvek a jeho adresa.
Metadata a místo: EXIF, XMP a IPTC; kde byla fotka pořízena, je samostatné oprávnění, nezaškrtnuté.
Popis a poznámka: Popis, který napsal místní model, a vaše poznámka.
Náhled a větší náhled: Obrázek o velikosti nejvýše 512 pixelů, u většího náhledu 2 048.
Úplná cesta: Kde soubor na disku je, aby si ho rozšíření přečetlo samo. Nezaškrtnuté.
Přidávat a odebírat štítky: Štítky, které už knihovna má, jako jeden krok, který lze vrátit zpět.
Příkazy a panely: Jeho položky v nabídkách a místa, kde se ukazují jeho panely.
```

V části **Které soubory** zvolte všechny složky knihovny, nebo jen některé. Soubor mimo ně se nikdy nepředá ani nejmenuje. Změna oprávnění nebo části **Které soubory** platí od příštího volání rozšíření.

## Odsouhlaste příkaz, kterým se spouští

Většina rozšíření jsou programy, které aplikace spustí, až jsou poprvé potřeba. Přehled ukazuje přesný příkaz, například `Spustí server.mjs s Node 20.11 (C:\Program Files\nodejs\node.exe)`, a nic se nespustí, dokud nestisknete **Nainstalovat**. Program běží bez okna, nejvýše s 1 GiB paměti a 16 procesy. Zastaví se po několika minutách bez volání a také když aplikaci ukončíte.

```facts
Program | Nic se neinstaluje | Rozšíření si nese vlastní .exe. Nejsnazší ke sdílení.
Node | Node.js tak nový, jak žádá | Aplikace najde node a ověří jeho verzi.
Python | Python tak nový, jak žádá | Aplikace najde py nebo python a ověří jeho verzi.
Docker | Spuštěný Docker Desktop | Rozšíření je kontejner, který aplikace spouští a zastavuje. Než rozšíření použijete, spusťte Docker Desktop. První spuštění trvá déle: Docker stahuje obraz rozšíření a fronta to ukazuje.
Příkaz | Co příkaz potřebuje | Spustí se, jak je napsaný, a uvidíte ho celý.
```

Když něco chybí, rozšíření zůstane vypnuté a jeho řádek řekne co, například **Nenalezeno: Node.js**, s odkazem, kde ho získat. Aplikace jen kontroluje: sama nic z toho nikdy neinstaluje. Pokud se program nebo jeho soubory později změní, rozšíření se vypne, dokud se na ně znovu nepodíváte.

## Related

- [Používání rozšíření](extensions-in-use.md)
- [Psaní rozšíření](writing-extensions.md)
- [Soukromí](privacy.md)
