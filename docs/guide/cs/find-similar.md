---
id: guide.find-similar
title: Hledání podobných obrázků
chapter: Hledání
lead: Začněte od kteréhokoli obrázku, nebo od obrázku, který přetáhnete či vložíte zvenčí, a aplikace najde obrázky ve vaší knihovně, které mu jsou nejpodobnější.
version: 0.1.0
minutes: 4
screens: [boards 25, 71, 72, 112]
translatedFrom: c708bc35074cbaedfb10d109035aacc6e4c9cd6ecaee24452e91d1cf07899a88
---

# Hledání podobných obrázků

Najít podobné hledá obrázky, které zobrazují něco podobného: stejnou pózu, stejný druh zbroje, stejné světlo. Běží na vašem počítači s modelem podobnosti obrázků. Jakmile si model stáhnete, čte vaše obrázky na pozadí.

## Z obrázku nebo dlaždice

1. Klikněte na obrázek ve složce pravým tlačítkem a zvolte **Najít podobné**, nebo stiskněte <kbd>Shift</kbd>+<kbd>S</kbd>. Stejná klávesa funguje i v prohlížeči.
2. Otevře se karta, například **Podobné: knight_03.png**, s nejbližšími shodami nahoře. Každá dlaždice ukazuje, jak moc je podobná.
3. Chcete-li hledat jinde, otevřete nad obrázky **Kde** a zvolte **Celá knihovna**, složku, nebo složku se všemi složkami v ní.

Když máte vybraných obrázků víc, nabídka místo toho říká **Najít obrázky podobné těmto**. Karta pak najde obrázky podobné všem dohromady, ne jen jednomu z nich. Když se ve složce nic podobného nenajde, **Hledat v celé knihovně** hledání rozšíří.

> **Note**
> Hledání podobných nemůže z obrázku začít, dokud ho model podobnosti obrázků nepřečte. Do té doby je položka nabídky šedá a říká proč. Model získáte v Modelech v části **Hledání obrázků**.

## Z obrázku mimo knihovnu

1. Stiskněte **Hledat pomocí obrázku**, tlačítko hned za polem hledání.
2. Přetáhněte na ně obrázek z Průzkumníka nebo webového prohlížeče, vložte ho, nebo stiskněte **Vybrat soubor…**.

Obrázek můžete přetáhnout i rovnou na tlačítko nebo na pole hledání. Nebo, když máte obrázek ve schránce, třeba snímek obrazovky, stiskněte ve složce <kbd>Ctrl</kbd>+<kbd>V</kbd>. Najednou můžete hledat pomocí až 20 obrázků. Karta funguje stejně jako výše a nahoře ukazuje obrázek, pomocí kterého jste hledali.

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
T: Štítky
S: Přidat do oblíbených
```

## Co se nikdy neodesílá

Žádná část hledání neopustí váš počítač. Model běží přímo na něm a vaše obrázky ani ty, pomocí kterých hledáte, se nikam neposílají. Obrázek zvenčí se nepřidá do knihovny a po zavření jeho karty se z něj nic neuchová, pokud ho neuložíte.

## Related

- [Skupiny podobných obrázků](look-alikes.md): podobné obrázky shromážděné z celé vaší knihovny.
- [Hledání podle barvy](search-colour.md): obrázky s paletou podobnou jinému obrázku.
- [Modely a balíček GPU](models.md)
