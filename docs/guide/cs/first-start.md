---
id: guide.first-start
title: První spuštění
chapter: Začínáme
lead: Kde aplikace uchovává vaši knihovnu, jak přidat první složku knihovny a co aplikace dělá na pozadí a při spuštění, zatímco se s vašimi obrázky seznamuje.
version: 0.1.0
minutes: 4
screens: [boards 14, 16, 44, 177]
translatedFrom: ce7ff4d35089b76c0513fb0ea840f471074a66c3e72554b78f43ee4827dd15d8
---

# První spuštění

Když se aplikace otevře poprvé, ukáže vaši složku Obrázky. Jakoukoli složku můžete procházet hned, i s náhledy. Abyste ale mohli reference označovat štítky a hledat v nich, musíte aplikaci říct, ve kterých složkách jsou. Z nich se stanou vaše složky knihovny.

## Kde je knihovna uložená

Štítky, poznámky, odpovědi a náhledy se ukládají do vlastní datové složky aplikace, odděleně od vašich obrázků. Na začátku je to složka `reflib` ve vaší složce AppData. Vaše obrázky se do ní nikdy nepřesouvají.

Chcete-li ji mít jinde, třeba na rychlejším nebo větším disku:

1. Otevřete **Nastavení** a pak **Úložiště**.
2. U položky **Datová složka** stiskněte **Přesunout**.
3. Zvolte prázdnou složku.
4. Stiskněte **Přesunout a restartovat**.

Aplikace se restartuje a vše do nové složky zkopíruje. Stará složka zůstane, jak je; aplikace ji nikdy nesmaže.

> **Tip**
> Nejlepší místo pro datovou složku je SSD, protože se pak náhledy při posouvání ukazují rychleji.

## Přidejte první složku knihovny

Dokud nemáte žádnou složku knihovny, ukazuje otevřená složka kartu **Začněte složkou knihovny**. Vysvětluje, co je složka knihovny a kam aplikace ukládá, co se o vašich obrázcích dozví.

- Stisknutím **Udělat ze složky Obrázky složku knihovny** z otevřené složky uděláte složku knihovny. Když nejdřív otevřete jinou složku, tlačítko říká **Udělat z této složky složku knihovny**.
- Nebo stiskněte **Přidat jinou složku…** a vyberte složku, ve které máte reference.
- Chcete-li mít datovou složku jinde, stiskněte **Změnit…** vedle jejího současného umístění hned teď, ještě před přidáním první složky. Pozdější přesun znamená všechno kopírovat.

![Složka mimo knihovnu při prvním spuštění, s kartou, která nabízí udělat z ní složku knihovny.](../img/cs/first-start.png)

Složka se objeví pod **Složky knihovny** a oznámení řekne **Složka je přidaná do knihovny. Náhledy se vytvářejí na pozadí**. Do knihovny patří vše, co v ní je, včetně podsložek. Jakmile máte složku knihovny, karta zmizí.

Další složky přidáte později v postranním panelu: stiskněte tlačítko nabídky vedle **Složky knihovny** a zvolte **Přidat složku knihovny…**. Nebo složku prostě otevřete: složka mimo knihovnu říká **Tato složka není v knihovně. Zobrazuje jen náhledy: žádné štítky ani hledání podle obsahu.** Vedle této zprávy stiskněte **Přidat do knihovny**.

## Co se nejdřív děje na pozadí

Aplikace novou složku projde a vytvoří náhled každého obrázku. U velké knihovny to chvíli trvá, proto se to děje na pozadí, ve frontě. Co je na obrazovce, má vždy přednost, takže složka, na kterou se díváte, se zaplní hned.

Postup ukazuje ukazatel práce na liště karet vedle **Nástroje**, například **Náhledy: 1 200 z 8 400**. Stisknutím **Pozastavit** práci na chvíli zastavíte, **Pokračovat** ji znovu rozběhne. Práce také sama počká, dokud je vpředu program na celou obrazovku, třeba hra.

Navržené štítky, hledání podobných a hledání podle významu potřebují modely, které stáhnete, jen pokud o ně stojíte. Vše ostatní funguje i bez nich.

## Co říká úvodní okno

Většinou se aplikace otevře rovnou do vašich složek. Někdy se nejdřív ukáže malé okno:

- **Kontrola knihovny**: po aktualizaci, nebo když se aplikace minule neukončila správně, zkontroluje soubor knihovny dřív, než ho otevře. Nic se nemění.
- **Aktualizace knihovny**: nová verze převádí knihovnu na novou podobu. Nejdřív se uloží její kopie.
- **Datová složka není dostupná**: disk s datovou složkou je možná odpojený. Připojte ho a stiskněte **Zkusit znovu**, nebo zvolte **Zvolit jinou datovou složku**.

> **Note**
> Když datová složka chybí, aplikace na ni počká a nezačne s prázdnou knihovnou. Vaše štítky a poznámky jsou právě v této složce.

Pokud kontrola zjistí, že je soubor knihovny poškozený, okno to řekne a nabídne cesty dál: nejnovější kopii knihovny, která projde kontrolou, nebo novou knihovnu, naplněnou z posledního exportu, pokud nějaký máte. **Přesto otevřít** otevře poškozený soubor tak, jak je; nedoporučuje se to, protože některé štítky nebo poznámky se mohou načíst chybně nebo ztratit. Nenabízí se, když je soubor poškozený natolik, že ho nelze otevřít, nebo když by ho tato verze musela nejdřív aktualizovat. Nic se nesmaže; poškozený soubor zůstane v datové složce.

## Related

- [Složky knihovny a ostatní složky](library-folders.md)
- [Orientace v aplikaci](window.md)
- [Práce na pozadí a fronta](queue.md)
