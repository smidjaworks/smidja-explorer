---
id: guide.extensions
title: Přidání rozšíření
chapter: Rozšíření
lead: Rozšíření je malý program, který máte u sebe a který aplikace volá v určených chvílích a vykresluje jeho panely. Přidáte ho, zvolíte, co smí dostat, a odsouhlasíte příkaz, kterým se spouští.
version: 0.1.0
minutes: 5
screens: [boards 189, 190, 191, 201]
translatedFrom: cec1627d99fb5aa8d58b701268267c4dc43ac2294af57e836c36b036c6d8f227
---

# Přidání rozšíření

Rozšíření je váš vlastní nástroj v tomto počítači: malý program, skript nebo kontejner. Aplikace ho volá ve chvílích, pro které je udělaný, třeba když zvolíte některý z jeho příkazů, a co odpoví, vykreslí vlastními tlačítky, seznamy a obrázky. Jeho panely proto vypadají a chovají se jako zbytek aplikace. Do aplikace samotné se rozšíření nikdy nedostane; jen odpovídá, když se ho aplikace zeptá.

## Co rozšíření umí

```props
Příkaz: Položka v části Rozšíření v nabídce výběru nebo složky. Dokud pracuje, má svůj řádek ve frontě.
Panel: Co odpoví, například seznam obrázků s tlačítkem, aplikace vykreslí v dialogu.
Štítky: Štítky, které přidá nebo odebere, jako jeden krok, který lze vrátit zpět.
Události: Může dostávat zprávy o změnách souborů a štítků, aby si udržovalo něco vlastního aktuální.
```

Některé věci se nenabízejí nikdy, ať dovolíte cokoli: přesouvání, kopírování, přejmenování nebo mazání vašich souborů, změny nastavení a vracení změn zpět za vás.

## Přidejte rozšíření

1. Otevřete **Nastavení** a zvolte **Rozšíření**.
2. Stiskněte **Přidat** a zvolte, jak jste rozšíření získali.
3. Přečtěte si přehled a stiskněte **Nainstalovat**.

```props
Ze souboru…: Soubor .smidja-extension. Stejný přehled otevře i dvojklik na takový soubor v Průzkumníkovi Windows nebo jeho přetažení do okna.
Ze složky…: Složka se souborem extension.json, která zůstane, kde je. Slouží k psaní rozšíření: objeví se, když v nabídce Další zaškrtnete Režim pro vývojáře.
Podle adresy…: Nástroj, který spouštíte sami, ve WSL, v Dockeru nebo jako službu, na adrese v tomto počítači.
```

Zatímco čtete přehled, nic neběží. Ukazuje název rozšíření, co o sobě říká, že dělá, služby, které podle svých slov kontaktuje, oprávnění, o která žádá, a příkaz, kterým by se spustilo.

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
Originál: Samotná data souboru, jeden soubor na volání. Nezaškrtnuté, s upozorněním.
Přidávat a odebírat štítky: Štítky, které už knihovna má, jako jeden krok, který lze vrátit zpět.
Příkazy a panely: Jeho položky v nabídkách a místa, kde se ukazují jeho panely.
```

V části **Které soubory** zvolte všechny složky knihovny, nebo jen některé. Soubor mimo ně se nikdy nepředá ani nejmenuje. Platí i pravidla **Soukromí** pro to, co se nikdy neodesílá, pokud je pro dané rozšíření nevypnete.

## Odsouhlaste příkaz, kterým se spouští

Většina rozšíření jsou programy, které aplikace spustí, až jsou poprvé potřeba. Přehled ukazuje přesný příkaz, například `Spustí server.mjs s Node 20.11 (C:\Program Files\nodejs\node.exe)`, a nic se nespustí, dokud nestisknete **Nainstalovat**. Program běží bez okna, nejvýše s 1 GiB paměti a 16 procesy. Zastaví se po několika minutách bez volání a také když aplikaci ukončíte.

```facts
Program | Nic se neinstaluje | Rozšíření si nese vlastní .exe. Nejsnazší ke sdílení.
Node | Node.js tak nový, jak žádá | Aplikace najde node a ověří jeho verzi.
Python | Python tak nový, jak žádá | Aplikace najde py nebo python a ověří jeho verzi.
Docker | Spuštěný Docker Desktop | Rozšíření je kontejner, který aplikace spouští a zastavuje. Než rozšíření použijete, spusťte Docker Desktop.
Příkaz | Co příkaz potřebuje | Spustí se, jak je napsaný, a uvidíte ho celý.
```

Když něco chybí, rozšíření zůstane vypnuté a jeho řádek řekne co, například **Potřebuje Node 18 nebo novější**, s odkazem, kde ho získat. Aplikace jen kontroluje: sama nikdy nic neinstaluje. Pokud se program nebo jeho soubory později změní, rozšíření se vypne, dokud se na ně znovu nepodíváte.

## Related

- [Používání rozšíření](extensions-in-use.md)
- [Psaní rozšíření](writing-extensions.md)
- [Soukromí](privacy.md)
