---
id: guide.find-similar
title: Hledání podobných obrázků
chapter: Hledání
lead: Z kteréhokoli obrázku, nebo z obrázku, který přetáhnete či vložíte zvenčí, najde aplikace obrázky ve vaší knihovně, které mu jsou nejpodobnější.
version: 0.1.0
minutes: 4
screens: [boards 25, 71, 72, 112]
translatedFrom: 04145c15f6446798ad756d796555fff28104b4ff3ddb13b9110ca03494c6415a
---

# Hledání podobných obrázků

Najít podobné hledá obrázky podobné tím, co zobrazují: stejnou pózou, stejným druhem zbroje, stejným světlem. Funguje na vašem počítači s modelem podobnosti obrázků, který po stažení čte vaše obrázky na pozadí.

## Z obrázku nebo dlaždice

1. Klikněte na obrázek ve složce pravým tlačítkem a zvolte **Najít podobné**, nebo stiskněte <kbd>Shift</kbd>+<kbd>S</kbd>. Stejná klávesa funguje i v prohlížeči.
2. Otevře se karta, například **Podobné: knight_03.png**, s nejpodobnějšími obrázky nahoře. Každá dlaždice říká, jak moc je podobná.
3. Chcete-li hledat jinde, otevřete nad obrázky **Kde** a zvolte **Celá knihovna**, složku, nebo složku se všemi složkami pod ní.

Když je vybraných obrázků víc, nabídka říká **Najít obrázky podobné těmto**: karta najde obrázky podobné všem dohromady, ne jen jednomu z nich. Když se ve složce nic podobného nenajde, **Hledat v celé knihovně** hledání rozšíří.

> **Note**
> Dokud model podobnosti obrázků obrázek nepřečte, hledání podobných z něj začít nemůže; řádek nabídky je šedý a říká proč. Model získáte v Modelech v části **Hledání obrázků**.

## Z obrázku mimo knihovnu

1. Stiskněte **Hledat pomocí obrázku**, tlačítko za polem hledání.
2. Přetáhněte na ně obrázek z Průzkumníka nebo prohlížeče, vložte ho, nebo stiskněte **Vybrat soubor…**.

Obrázek můžete přetáhnout i rovnou na tlačítko nebo na pole hledání, nebo ve složce stisknout <kbd>Ctrl</kbd>+<kbd>V</kbd>, když máte obrázek ve schránce, například snímek obrazovky. Najednou se dá hledat pomocí až 20 obrázků. Karta je stejná jako výše a nahoře má obrázek, pomocí kterého jste hledali.

Vložený obrázek si ponecháte, když na jeho kartě stisknete **Uložit do složky…**.

## Označte štítky obrázky vybrané ve výsledcích

1. Vyberte obrázky na kartě: <kbd>Ctrl</kbd> a kliknutí vybere jeden, <kbd>Mezerník</kbd> ten pod kurzorem, <kbd>Ctrl</kbd>+<kbd>A</kbd> všechny.
2. Na liště dole stiskněte **Štítky**, nebo <kbd>T</kbd>, a přidejte nebo odeberte štítky všem vybraným obrázkům.

Stejná lišta je přidá do oblíbených nebo do kolekce.

```keys
Enter: Otevřít obrázek
Mezerník: Vybrat nebo zrušit výběr
Ctrl A: Vybrat vše
Shift S: Znovu najít podobné, z vybraných obrázků
Shift C: Podobná paleta
T: Štítky
S: Přidat do oblíbených
```

## Co se nikdy neodesílá

Nic z hledání neopustí váš počítač: model běží na něm a vaše obrázky ani ty, pomocí kterých hledáte, se nikam neposílají. Obrázek zvenčí se nepřidá do knihovny a po zavření jeho karty se z něj nic neuchová, pokud ho neuložíte.

## Related

- [Skupiny podobných obrázků](look-alikes.md): podobné obrázky shromážděné z celé knihovny.
- [Hledání podle barvy](search-colour.md): obrázky s paletou podobnou jinému obrázku.
- [Modely a balíček GPU](models.md)
