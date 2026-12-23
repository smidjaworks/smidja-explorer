---
id: guide.find-similar
title: Hledání podobných obrázků
chapter: Hledání
lead: Začněte od kteréhokoli obrázku, nebo od obrázku, který přetáhnete či vložíte zvenčí, a aplikace najde obrázky ve vaší knihovně, které mu jsou nejpodobnější.
version: 0.1.0
minutes: 4
screens: [boards 25, 71, 72, 112, 221]
translatedFrom: bda5929f0d3993113eb95c0b8d20eb05b10c43ba3cc9242af886f4e682f5bccd
---

# Hledání podobných obrázků

Najít podobné hledá obrázky, které zobrazují něco podobného: stejnou pózu, stejný druh zbroje, stejné světlo. Běží na vašem počítači s modelem podobnosti obrázků. Jakmile si model stáhnete, čte vaše obrázky na pozadí.

## Z obrázku nebo dlaždice

1. Klikněte na obrázek ve složce pravým tlačítkem a zvolte **Najít podobné**, nebo stiskněte <kbd>Shift</kbd>+<kbd>S</kbd>. Stejná klávesa funguje i v prohlížeči.
2. Otevře se karta, například **Podobné: knight_03.png**, s nejbližšími shodami nahoře. Každá dlaždice ukazuje, jak moc je podobná.
3. Chcete-li hledat jinde, otevřete nad obrázky **Kde** a zvolte **Celá knihovna**, složku, nebo složku se všemi složkami v ní.

Když máte vybraných obrázků víc, nabídka místo toho říká **Najít obrázky podobné těmto**. Karta pak najde obrázky podobné všem dohromady, ne jen jednomu z nich. Když se ve složce nic podobného nenajde, **Hledat v celé knihovně** hledání rozšíří.

## Podobné podle obsahu, nebo podle rozvržení

Vedle **Kde** volí **Podobné podle**, co se počítá za podobné:

- **Obsahu**, podle modelu podobnosti obrázků: co je na obrázku, jeho námět a styl.
- **Rozvržení**: kde jsou čáry a hrany, bez ohledu na barvy. Skica najde svůj render, plochá verze tu stínovanou, výřez stejnou pózu. Nepotřebuje žádný model ani grafickou kartu. Každá dlaždice říká, jak moc je podobná, například **Rozvržení 91%**.

Když je zvolené Rozvržení, stiskněte na obrázku <kbd>I</kbd> a uvidíte **Proč je tady**: obě rozvržení vedle sebe, tmavší tam, kde je víc hran, s orámovanými místy, kde se liší nejvíc.

> **Note**
> Obsah potřebuje, aby obrázek přečetl model podobnosti obrázků. Do té doby, nebo na počítači bez podporované grafické karty, se Najít podobné otevře na **Rozvržení**, volba **Obsahu** je šedá a vedle ní je důvod. Model získáte v Modelech v části **Hledání obrázků**. Rozvržení dříve přidaných obrázků se čtou na pozadí, na řádku **Rozvržení** ve Frontě.

## Z obrázku mimo knihovnu

1. Stiskněte **Hledat pomocí obrázku**, tlačítko hned za polem hledání.
2. Přetáhněte na ně obrázek z Průzkumníka, vložte zkopírovaný, třeba z webového prohlížeče, nebo stiskněte **Vybrat soubor…**.

Obrázek můžete přetáhnout i rovnou na tlačítko nebo na pole hledání. Nebo, když máte obrázek ve schránce, třeba snímek obrazovky, stiskněte ve složce <kbd>Ctrl</kbd>+<kbd>V</kbd>. Najednou můžete hledat pomocí až 20 obrázků. Karta funguje jako ta výše a nahoře ukazuje obrázek, pomocí kterého jste hledali, ale hledá jen podle obsahu: potřebuje model podobnosti obrázků a podporovanou grafickou kartu.

Obrázek mimo knihovnu může být JPEG, PNG, WebP, GIF, AVIF nebo TIFF. Podle jiných formátů, třeba BMP, Photoshopu, raw z fotoaparátu, Clip Studio Paint, PureRefu nebo Krity, mimo knihovnu hledat nelze. Nejdřív obrázek uložte v jednom z těchto formátů, nebo přidejte jeho složku do knihovny: v knihovně se hledá stejně podle každého obrázku, který má náhled.

Vložený obrázek si ponecháte, když na jeho kartě stisknete **Uložit do složky…**.

## Označte štítky obrázky vybrané ve výsledcích

1. Vyberte obrázky na kartě: <kbd>Ctrl</kbd> a kliknutí vybere jeden, <kbd>Mezerník</kbd> vybere ten pod kurzorem a <kbd>Ctrl</kbd>+<kbd>A</kbd> všechny.
2. Na liště dole stiskněte **Štítky**, nebo <kbd>T</kbd>, a přidejte nebo odeberte štítky všem vybraným obrázkům najednou.

Stejná lišta je umí přidat do oblíbených nebo do kolekce.

```keys
Enter: Otevřít obrázek
Mezerník: Vybrat nebo zrušit výběr
Ctrl A: Vybrat vše
Shift S: Znovu najít podobné, od vybraných obrázků
Shift C: Podobná paleta
I: Proč je tady, podle rozvržení
T: Štítky
S: Přidat do oblíbených
```

## Co se nikdy neodesílá

Žádná část hledání neopustí váš počítač. Model běží přímo na něm a vaše obrázky ani ty, pomocí kterých hledáte, se nikam neposílají. Obrázek zvenčí se nepřidá do knihovny a po zavření jeho karty se z něj nic neuchová, pokud ho neuložíte.

## Related

- [Skupiny podobných obrázků](look-alikes.md): podobné obrázky shromážděné z celé vaší knihovny.
- [Hledání podle barvy](search-colour.md): obrázky s paletou podobnou jinému obrázku.
- [Modely a balíček GPU](models.md)
