---
id: guide.tag-manager
title: Pořádek ve štítcích
chapter: Štítky a kontrola
lead: Správce štítků vypisuje všechny vaše štítky. Štítky v něm přejmenujete a sloučíte, dáte jim jiné názvy, popíšete je a uklidíte názvy, které jsou si podobné.
version: 0.1.0
minutes: 5
screens: [boards 38, 49, 74, 111]
translatedFrom: 8057c4a53c635c3a6c28ed00da33fbe92560bff3a4e109cd79c95d3a3d029167
---

# Pořádek ve štítcích

Štítků časem přibývá z mnoha míst: z toho, co sami napíšete, z doprovodných souborů, z webů a od štítkovacích modelů. Táž věc pak má dva štítky nebo se jeden název píše třemi způsoby. Ve správci štítků to dáte do pořádku. Každá změna se v něm hned uloží a je to jeden krok, který můžete vrátit zpět.

Otevřete **Nástroje** a zvolte **Správce štítků**, nebo stiskněte <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>T</kbd>. Kdekoli v aplikaci má nabídka štítku také volbu **Spravovat tento štítek**.

## Najděte štítek a přejmenujte ho

1. Nahoře pište do pole **Najít štítek nebo jiný název**, nebo vlevo zvolte druh.
2. V tabulce vyberte štítek. Vpravo se otevře jeho panel.
3. Změňte jeho **Název** a stiskněte <kbd>Enter</kbd>.

Tabulka u každého štítku uvádí **Druh**, pro jaké soubory platí (**Platí pro**), jeho **Jiné názvy**, na kolika souborech je (**Soubory**) a na kolika je jen **Navrženo**. Kliknutím na záhlaví sloupce podle něj seřadíte. Druh změníte v panelu v poli **Druh**.

![Správce štítků: druhy vlevo, štítky v tabulce a panel zvoleného štítku knight.](../img/cs/tag-manager.png)

Pokud už nový název má jiný štítek stejného druhu, panel to oznámí a nabídne **Sloučit do něj**.

## Slučte štítky, které jsou totéž

1. V tabulce vyberte štítky: <kbd>Ctrl</kbd> a kliknutí přidá další.
2. Stiskněte **Sloučit vybrané (3)…**, nebo na některý z nich klikněte pravým tlačítkem.
3. V části **Ponechat název** zvolte, který název zůstane, nebo **Jiný název…** a napište nový.
4. Přečtěte si **Po sloučení** a stiskněte **Sloučit 3 štítky do „knight“**.

Soubory všech štítků přejdou k tomu, který zůstane, a ostatní názvy se stanou jeho jinými názvy, takže když je napíšete, pořád ho najdou. U jednoho štítku udělá totéž **Sloučit do jiného štítku** dole v jeho panelu.

> **Tip**
> Slučujte, když jsou dva štítky totéž. Když je název jen jiný způsob zápisu štítku, přidejte ho raději jako jiný název: žádné soubory se nepřesunou.

## Dejte štítku jiné názvy

Jiné názvy jsou jiné pravopisy, písma a názvy z webů pro týž štítek, například `雷電将軍` pro `raiden shogun`. Když jeden z nich napíšete, najdete štítek, a soubor, jehož doprovodný soubor nebo web ho uvádí, dostane štítek navržený.

1. Vyberte štítek.
2. V části **Jiné názvy** napište název do pole **Přidat název** a stiskněte <kbd>Enter</kbd>.

Jiný název odeberete v jeho nabídce volbou **Odebrat**. Pokud je jiný název ve skutečnosti samostatný štítek, zvolte **Toto je jiný štítek…**.

## Popište štítek a určete, pro co platí

1. Vyberte štítek.
2. Do pole **Popis** napište jednu nebo dvě věty: co ukazuje obrázek s tímto štítkem.
3. V části **Platí pro** zvolte **Libovolné**, **Obrázky** nebo **Videa**.

Popis zpřesní návrhy z obrázků a jejich popisů a díky němu může **Najít obrázky pro tento štítek** hledat podobné obrázky dřív, než budete mít příklady. **Jak se navrhuje** ukazuje slova, která se hledají v popisech obrázků. Štítek, který platí jen pro obrázky, se nikdy nenavrhne u videa. V části **Odkazy** si můžete schovat webové stránky o štítku; otevírají se v prohlížeči.

## Ukliďte podobné názvy

Vlevo sbírá **Vyžaduje pozornost** to, na co se vyplatí podívat. **Podobné názvy** vypisuje dvojice štítků s podobnými názvy, název, který je jiným názvem jiného štítku, a stejný název u dvou druhů.

1. Zvolte **Podobné názvy**.
2. U každé dvojice stiskněte **Sloučit do „knight“**, pokud z nich má být jeden štítek, nebo **Není totéž**.

Dvojice označená **Není totéž** se už znovu nevypíše. **Na žádném souboru** vypisuje štítky, které už nemá žádný soubor, a **Často používané, bez popisu** štítky, které se vyplatí popsat. Štítek smažete v jeho panelu tlačítkem **Odstranit štítek z 12 souborů**: soubory si ponechají vše ostatní.

## Related

- [Ruční přidávání štítků](tags-by-hand.md)
- [Odpovědi na navržené štítky v Kontrole](review.md)
- [Popisy](descriptions.md)
