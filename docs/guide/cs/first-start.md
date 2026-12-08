---
id: guide.first-start
title: První spuštění
chapter: Začínáme
lead: Kde aplikace uchovává vaši knihovnu, jak přidat první složku knihovny a co aplikace dělá na pozadí a při spuštění, zatímco se s vašimi obrázky seznamuje.
version: 0.1.0
minutes: 4
screens: [boards 14, 16, 44, 177]
translatedFrom: c741b9fe8366596931d938a77dc48d1abab690c15196955eb3a9c64ce78f4969
---

# První spuštění

Když se aplikace otevře poprvé, ukáže vaši složku Obrázky. Jakoukoli složku můžete procházet hned, i s náhledy. Abyste mohli reference označovat štítky a hledat v nich, řekněte aplikaci, ve kterých složkách jsou: to jsou vaše složky knihovny.

## Kde je knihovna uložená

Štítky, poznámky, odpovědi a náhledy se ukládají do vlastní datové složky aplikace, odděleně od vašich obrázků. Na začátku je ve složce AppData vašeho uživatele, pod názvem `reflib`. Vaše obrázky se do ní nikdy nepřesouvají.

Chcete-li ji mít jinde, třeba na rychlejším nebo větším disku:

1. Otevřete **Nastavení** a **Data a náhledy**.
2. U položky **Datová složka** stiskněte **Přesunout**.
3. Zvolte prázdnou složku.
4. Stiskněte **Přesunout a restartovat**.

Aplikace se restartuje a vše do nové složky zkopíruje. Stará složka zůstane beze změny; aplikace ji nikdy nesmaže.

> **Tip**
> Nejlepší místo pro datovou složku je SSD: náhledy se při posouvání ukazují rychleji.

## Přidejte první složku knihovny

Dokud nemáte žádnou složku knihovny, ukazuje otevřená složka kartu **Začněte složkou knihovny**. Říká, co je složka knihovny a kam aplikace ukládá, co se o vašich obrázcích naučí.

- Stisknutím **Udělat ze složky Obrázky složku knihovny** z otevřené složky složku knihovny uděláte. Když nejdřív otevřete jinou složku, tlačítko říká **Udělat z této složky složku knihovny**.
- Nebo stiskněte **Přidat jinou složku…** a vyberte složku, ve které máte reference.
- Chcete-li mít datovou složku jinde, stiskněte **Změnit…** vedle jejího umístění hned teď, před první složkou: pozdější přesun všechno kopíruje.

![Složka mimo knihovnu při prvním spuštění: karta nabízí udělat z ní složku knihovny.](../img/cs/first-start.png)

Složka se objeví pod **Složky knihovny** a oznámení řekne **Složka je přidaná do knihovny. Náhledy se vytvářejí na pozadí**. Do knihovny patří vše, co je pod ní, i podsložky. S první složkou knihovny karta zmizí.

Další složky přidáte později v postranním panelu: stiskněte tlačítko nabídky vedle **Složky knihovny** a zvolte **Přidat složku knihovny…**. Nebo složku otevřete: složka mimo knihovnu říká **Tato složka není v knihovně. Zobrazuje jen náhledy: žádné štítky ani hledání podle obsahu.** Vedle stiskněte **Přidat do knihovny**.

## Co se nejdřív děje na pozadí

Aplikace novou složku projde a vytvoří náhled každého obrázku. U velké knihovny to chvíli trvá, proto se to děje na pozadí, ve frontě. Co je na obrazovce, se vytvoří vždy jako první, takže složka, na kterou se díváte, se zaplní hned.

Jak daleko práce je, říká ukazatel práce na liště karet vedle **Nástroje**, například **Náhledy: 1 200 z 8 400**. Stisknutím **Pozastavit** práci na chvíli zastavíte, **Pokračovat** ji znovu rozběhne. Práce také sama počká, dokud je vpředu program na celou obrazovku, třeba hra.

Navržené štítky, hledání podobných a hledání podle významu potřebují modely, které stáhnete, jen pokud o ně stojíte. Do té doby funguje všechno ostatní.

## Co říká úvodní okno

Většinou se aplikace otevře rovnou do vašich složek. Někdy se nejdřív ukáže malé okno:

- **Kontrola knihovny**: po aktualizaci, nebo když se aplikace minule neukončila správně, zkontroluje soubor knihovny dřív, než ho otevře. Nic se nemění.
- **Aktualizace knihovny**: nová verze knihovnu převede na novou podobu. Nejdřív se uloží její kopie.
- **Datová složka není dostupná**: disk s datovou složkou je možná odpojený. Připojte ho a stiskněte **Zkusit znovu**, nebo **Zvolit jinou datovou složku**.

> **Note**
> Když datová složka chybí, aplikace na ni počká a nezačne prázdnou knihovnu. Vaše štítky a poznámky jsou právě v této složce.

Pokud kontrola zjistí, že je soubor knihovny poškozený, okno to řekne a nabídne kopii uloženou před aktualizací, novou knihovnu naplněnou z posledního exportu, nebo novou prázdnou knihovnu. Nic se nesmaže: poškozený soubor zůstane v datové složce.

## Related

- [Složky knihovny a ostatní složky](library-folders.md)
- [Orientace v aplikaci](window.md)
- [Práce na pozadí a fronta](queue.md)
