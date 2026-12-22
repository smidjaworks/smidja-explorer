---
id: guide.tag-manager
title: Pořádek ve štítcích
chapter: Štítky a kontrola
lead: Správce štítků vypisuje všechny vaše štítky. Můžete je v něm přejmenovat a sloučit, dát jim jiné názvy, popsat je a uklidit názvy, které jsou si podobné.
version: 0.1.0
minutes: 6
screens: [boards 38, 49, 74, 111, 230, 231, 262, 263]
translatedFrom: 8018dbfa8f918baf26f51ab62a5f3724bc2e3ab6c48639f6160298271f0ee5c2
---

# Pořádek ve štítcích

Štítků časem přibývá z nejrůznějších míst: z toho, co sami napíšete, z doprovodných souborů, z webů a od štítkovacích modelů. Táž věc pak má dva štítky nebo se jeden název píše třemi způsoby. Ve správci štítků to dáte do pořádku. Každá změna se v něm hned uloží a každou můžete vrátit zpět.

Otevřete **Nástroje** a zvolte **Správce štítků**, nebo stiskněte <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>T</kbd>. Kdekoli se v aplikaci štítek objeví, má jeho nabídka také volbu **Spravovat tento štítek**.

## Najděte štítek a přejmenujte ho

1. Nahoře pište do pole **Najít štítek nebo jiný název**, nebo vlevo zvolte druh.
2. V tabulce vyberte štítek. Vpravo se otevře jeho panel.
3. Změňte jeho **Název** a stiskněte <kbd>Enter</kbd>.

Tabulka u každého štítku uvádí, kolik souborů ho má (**Soubory**) a na kolika je jen **Navrženo**. Čím je tabulka širší, tím víc ukáže: jeho **Druh** a **Jiné názvy**, pak pro jaké soubory platí (**Platí pro**) a jeho **Popis**. Kliknutím na záhlaví sloupce podle něj seřadíte. Druh štítku změníte v panelu v poli **Druh**. **Nový štítek** nebo <kbd>Ctrl</kbd>+<kbd>N</kbd> vytvoří štítek dřív, než ho má nějaký soubor.

Na velmi široké obrazovce se vedle panelu ukážou soubory vybraného štítku, nejnovější první, a jedním kliknutím i soubory, na kterých je jen navržen. Dvojklikem soubor otevřete v prohlížeči, tlačítkem **Zobrazit vše** je uvidíte všechny jako pohled na složku filtrovaný podle štítku.

![Správce štítků: druhy vlevo, štítky v tabulce a panel vybraného štítku knight.](../img/cs/tag-manager.png)

Pokud už nový název má jiný štítek stejného druhu, panel vám to řekne a nabídne **Sloučit do něj**.

## Slučte štítky, které jsou totéž

1. V tabulce vyberte štítky. <kbd>Ctrl</kbd> a kliknutí přidá další.
2. Stiskněte **Sloučit vybrané (3)…**, nebo na některý z nich klikněte pravým tlačítkem.
3. V části **Ponechat název** zvolte, který název zůstane, nebo zvolte **Jiný název…** a napište nový.
4. Zkontrolujte **Po sloučení** a stiskněte **Sloučit 3 štítky do „knight“**.

Všechny soubory přejdou ke štítku, který ponecháte, a ostatní názvy se stanou jeho jinými názvy, takže ho podle nich pořád najdete. U jednoho štítku udělá totéž **Sloučit do jiného štítku** dole v jeho panelu.

> **Tip**
> Slučujte, když dva štítky znamenají totéž. Když je název jen jiný způsob zápisu štítku, přidejte ho raději jako jiný název a žádné soubory se nemusí přesouvat.

## Dejte štítku jiné názvy

Jiné názvy jsou jiné pravopisy, písma nebo názvy z webů pro týž štítek, například `雷電将軍` pro `raiden shogun`. Když jeden z nich napíšete, štítek najdete, a pokud ho používá doprovodný soubor nebo web nějakého souboru, štítek se tomu souboru navrhne.

1. Vyberte štítek.
2. V části **Jiné názvy** napište název do pole **Přidat název** a stiskněte <kbd>Enter</kbd>.

Jiný název odeberete v jeho nabídce volbou **Odebrat**. Pokud je jiný název ve skutečnosti samostatný štítek, zvolte **Toto je jiný štítek…**.

## Popište štítek a určete, pro co platí

1. Vyberte štítek.
2. Do pole **Popis** napište, co ukazuje obrázek s tímto štítkem, na každý řádek jedno spojení. Několik prostých spojení najde víc než jedna dlouhá věta.
3. V části **Platí pro** zvolte **Libovolné**, **Obrázky** nebo **Videa**.

Popis zpřesní návrhy z obrázků a jejich popisů. Díky němu také může **Najít obrázky pro tento štítek** hledat odpovídající obrázky dřív, než mu dáte příklady. **Jak se navrhuje** ukazuje slova, která hledá v popisech obrázků. Štítek, který platí jen pro obrázky, se nikdy nenavrhne u videa. **Odkazy** uchovávají webové stránky o štítku, které se otevírají v prohlížeči.

## Nechte štítek přidávat automaticky

Pokud obrazový model některý štítek pozná spolehlivě, může ho přidávat sám a neptat se vás. Na začátku je to u všech štítků vypnuté. Volbu uvidíte u štítků, které mají popis nebo dost příkladů, jakmile je nainstalovaný obrazový model.

1. Vyberte štítek a v jeho panelu najděte **Přidávat automaticky**.
2. V poli **Od (%)** nastavte, jak jistý si musí obrazový model být, od 50 do 99. Nižší číslo najde víc souborů a častěji se mýlí. Panel ukazuje, kolik souborů by štítek dostalo teď.
3. Zapněte přepínač. Aplikace ukáže soubory, u kterých si je nejméně jistá, protože tam bývají chyby. Tlačítkem **Zobrazit všechny** si je nejdřív projdete, tlačítkem **Přidat 120 souborům** štítek přidáte.

Štítky **fotografie** a **ilustrace** aplikace s větším modelem SigLIP 2 rozliší i bez vašich příkladů. Tyto dva štítky mají navíc volbu **Jak rozhodovat**:

- **Vyváženě** spojí dvě skóre do jednoho a najde nejvíc souborů.
- **S větší jistotou** navíc požaduje, aby každé z obou skóre mělo aspoň 80 %. Najde méně souborů a méně často se mýlí.

Skici se počítají mezi ilustrace a velmi realistický obrázek vytvořený AI může dál projít jako fotografie. Jakmile potvrdíte pět souborů, učí se aplikace i z vašich a volba zmizí. Když některé médium popíšete vlastními slovy, rozlišují se všechna podle popisů.

Nové soubory pak dostanou štítek, jakmile je model přečte. **Co pravidlo udělalo** vypisuje každé takové přidání a **Vzít zpět** ho celé zase odebere. Štítky, které jste sami potvrdili, zůstanou a štítek, který jste odmítli, se už nepřidá.

V prohlížeči je u takového štítku napsáno **Přidalo vaše pravidlo**. Tlačítkem **Potvrdit** ho přijmete za svůj, tlačítkem **Není to illustration** ho odeberete. Aplikace se učí jen z vašich vlastních odpovědí, takže se pravidlo nemůže učit z vlastních chyb. Štítky se zapnutým pravidlem vypíše filtr **Přidávat automaticky** nad tabulkou.

## Dejte štítku obrázek

Štítek může mít vlastní obrázek. Ukazuje se vedle jeho názvu v postranním panelu a v seznamech, větší pak v jeho panelu. Bez něj ukazuje osoba rozpoznávaná podle obličeje svůj obličej a každý jiný štítek ikonu svého druhu.

1. Vyberte štítek a pod jeho názvem stiskněte **Vybrat obrázek…**. Pokud už ukazuje obrázek nebo obličej, tlačítko se jmenuje **Změnit obrázek**.
2. Vyberte některý ze souborů s tímto štítkem, nebo stiskněte **Jiný soubor z knihovny…** či **Ze souboru na disku…**.
3. Přetáhněte výřez na část, kterou chcete. Zvětšíte a zmenšíte ho kolečkem myši nebo posuvníkem **Velikost**, pohnete jím i šipkami.
4. Stiskněte **Použít tento obrázek**.

Začít můžete i od obrázku: klikněte na něj pravým tlačítkem a zvolte **Použít jako obrázek štítku…**. Obrázek tím štítek nedostane a žádný soubor se nezmění ani nepřesune. Aplikace si uloží vlastní malou kopii, takže obrázek štítku zůstane, i když soubor později zmizí. Odeberete ho volbou **Odebrat obrázek**, u osoby volbou **Zpět k obličeji**.

## Ukliďte podobné názvy

Vlevo sbírá **Vyžaduje pozornost** to, na co se vyplatí podívat. **Podobné názvy** vypisuje dvojice štítků s podobnými názvy, názvy, které jsou zároveň jiným názvem jiného štítku, a stejný název použitý u dvou druhů.

1. Zvolte **Podobné názvy**.
2. U každé dvojice stiskněte **Sloučit do „knight“**, pokud z nich má být jeden štítek, nebo **Není totéž**.

Dvojice označená **Není totéž** se už znovu nevypíše. **Na žádném souboru** vypisuje štítky, které už nemá žádný soubor, a **Často používané, bez popisu** štítky, které se vyplatí popsat. Štítek smažete v jeho panelu tlačítkem **Odstranit štítek z 12 souborů**. Soubory si ponechají vše ostatní.

**Jiné názvy k prohlédnutí** vypisují jiné názvy, které možná patří jinému štítku. **Názvy z webů** vás přivedou k novým názvům, které čekají v Kontrole. **Ignorované názvy** vypisují názvy, které se nikdy nenavrhují: ty, o kterých jste řekli, že nejsou štítky, a pár dalších, které přišly s aplikací; **Přestat ignorovat** dovolí název znovu navrhovat.

## Related

- [Ruční přidávání štítků](tags-by-hand.md)
- [Odpovědi na navržené štítky v Kontrole](review.md)
- [Popisy](descriptions.md)
