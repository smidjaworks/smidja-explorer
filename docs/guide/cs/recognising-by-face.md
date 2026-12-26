---
id: guide.recognising-by-face
title: Rozpoznání osoby podle obličeje
chapter: Štítky a kontrola
lead: U osoby, kterou jste označili štítkem, umí aplikace podle obličeje najít vaše další fotografie s ní. Zapnete to u štítků, které si vyberete, potvrdíte, co je správně, a v prohlížeči aplikaci řeknete, čí obličej to je.
version: 0.1.0
minutes: 4
screens: [boards 146, 147, 151, 156, 159, 213]
translatedFrom: 2cb2bf53cc675a98a0e78a43692d93067d2af7e36f47682bd2981b93fc78801b
---

# Rozpoznání osoby podle obličeje

Řekněme, že máte deset fotografií cosplayerky nebo modelky označených jejím jménem a stovky dalších bez štítku. Aplikace se umí podívat na obličeje na označených fotografiích a navrhnout stejný štítek všude, kde uvidí podobný obličej. Dělá to jen u štítků osob, u kterých to zapnete, a jen na fotografiích. Nikdy nepojmenovává lidi, které jste neoznačili. Jejich obličeje se ukážou ve skupinách v části **Lidé**, kde je můžete pojmenovat, pokud budete chtít. Nic neopouští váš počítač.

## Stáhněte si modely obličejů

Práci dělají dva modely. Jeden hledá obličeje na fotografii a druhý porovnává každý obličej s vašimi příklady. Oba běží na vaší grafické kartě.

1. Otevřete **Nastavení** a potom **Modely**.
2. Přejděte k poslední části, **Obličeje**.
3. Pod každým z jejích dvou nadpisů stáhněte jeden model.

Dokud se nepoužívají oba modely, nic se neporovnává. Používat se musí i model podobnosti obrázků z části **Hledání obrázků**. Kroky od fotografie k návrhu ukazuje článek [Jak aplikace přichází na své návrhy](how-suggestions-work.md).

## Zapněte to u osoby

1. Otevřete **Nástroje**, zvolte **Správce štítků** a vyberte štítek osoby.
2. V jeho panelu zapněte **Rozpoznávat podle obličeje**.

Pokud je osoba zařazená jako postava nebo obecný štítek, přepínač nemá. Panel místo toho vysvětlí, že přepínač je jen pro osoby, a nabídne **Změnit na osobu**. Tím se změní druh štítku, což můžete vrátit klávesami <kbd>Ctrl</kbd>+<kbd>Z</kbd>, a přepínač se objeví, vypnutý.

Řádky pod přepínačem ukazují, jak na tom štítek je: kolik vašich obrázků má použitelný obličej, kolik fotografií ještě chybí, nebo kolik obličejů se používá. Než aplikace něco navrhne, potřebuje pět zřetelných obličejů osoby. Když o to požádá, potvrďte několik dalších fotografií s ní.

Pod řádky ukazuje část **Použité obličeje** obličeje, podle kterých se štítek rozpoznává. Pokud některý patří někomu jinému, stiskněte ho a zvolte řádek, který říká, že to tato osoba není.

> **Note**
> První štítek, který zapnete, spustí modely obličejů na všech vašich fotografiích, což ve velké knihovně chvíli trvá. Fronta to ukazuje jako **Hledání obličejů** a **Čtení obličejů**. Na kresby se aplikace nikdy nedívá.

## Odpovězte na návrhy

Fotografie nalezené podle obličeje přicházejí do části **Kontrola** stejně jako každý jiný návrh. Chcete-li vidět jen je, nastavte **Nalezeno v** na model obličejů. U každého obrázku ukazuje část **Proč** obličej, který se shodoval, vyříznutý z obrázku.

Štítek osoby rozpoznávaný podle obličeje má vedle svého jména v postranním panelu a na kartě **Správce štítků** jeden ze svých obličejů. Malé číslo za ním říká, kolik obrázků čeká na vaši odpověď. Když ho stisknete, otevře se osoba v části **Lidé**, kde můžete odpovědět na její navržené obličeje.

Chcete-li sami projít další možnosti, zvolte v nabídce štítku **Najít obrázky pro tento štítek**. U osoby rozpoznávané podle obličeje seřadí vaše fotografie podle toho, jak jsou si obličeje podobné, nejpodobnější první, s rámečkem kolem obličeje, který se shodoval. Zaškrtněte ty správné a potvrďte je najednou.

## Hledejte osobu

Napište do pole hledání `person:` a jméno, nebo osobu vyberte ze seznamu pod ním. Hledání najde obrázky se štítkem a k nim ty, na kterých se obličej osoby rozpoznal, pokud se modely obličejů používají a štítek má zapnuté **Rozpoznávat podle obličeje**. Jinak najde jen obrázky se štítkem a pruh vysvětlí proč, s tlačítkem **Otevřít štítek** nebo **Otevřít Modely**.

Pod každým obrázkem řádek říká, jak se našel: **Se štítkem**, podle obličeje s tím, jak jistá shoda je, nebo **Se štítkem i podle obličeje**. Obrázek nalezený podle obličeje ukazuje obličej, který se shodoval. Řádek nad výsledky spočítá oba druhy a za ním jsou dvě tlačítka. Jedno ukáže jen obrázky nalezené podle obličeje, které ještě nemají štítek, abyste je mohli označit najednou. Druhé otevře ty nejisté v části **Kontrola**.

`tag:` se jménem dál najde jen obrázky, které jste označili, a `-person:` vynechá oba druhy. Asistenti a `smidja` najdou jen obrázky se štítkem.

## Řekněte, čí obličej to je

Otevřete fotografii v prohlížeči. Panel má část **Obličeje** s řádkem pro každý nalezený obličej.

1. Zapněte **Zobrazit na obrázku**, aby se kolem každého obličeje nakreslil rámeček, nebo ukažte na řádek.
2. Stiskněte řádek obličeje nebo jeho rámeček.
3. Zvolte **To je…** a vyberte osobu, nebo napište nové jméno.

U navrženého obličeje řeknete ano hned tlačítkem **Ano** na jeho řádku a ne tlačítkem **Není to Mira Hoshi** vedle něj. Klávesy <kbd>Y</kbd> a <kbd>R</kbd> udělají totéž u obličeje, na který ukazujete, nebo u obličeje otevřeného z části **Lidé**; odtud pak prohlížeč přejde na další navržený obličej té osoby, na stejné fotografii nebo na další, a <kbd>Tab</kbd> přejde na další obličej bez odpovědi. Když řeknete, čí obličej to je, štítek se přidá k obrázku a obličej se stane příkladem, a to tím nejlepším, jaký štítek může mít. Takto také odpovíte u obrázku, na kterém je několik lidí.

Odpovědí ne té osobě odeberete jen ten jeden obličej. Už se u ní nikdy nenavrhne a na to, jak se porovnávají její ostatní obličeje, to nemá vliv. Pokud je jí někdo hodně podobný, jeho další obličeje se budou navrhovat dál, dokud na každý neodpovíte. Jistota shody nezávisí na tom, kolik má osoba příkladů: někdo s padesáti příklady obličeje se porovnává na stejné stupnici jako někdo s pěti.

Na obrázku, který už štítek osoby má, aplikace pojmenuje obličej, který štítek používá jako příklad, a řádek ukáže jméno s poznámkou **Podle štítku obrázku**. Není to vaše odpověď a nic se neukládá, ale obličej už se za tu osobu počítá, takže není co potvrzovat. **Změnit** určí někoho jiného a v nabídce obličeje je řádek, kterým řeknete, že to ta osoba není.

```keys
P: Obličeje na obrázku zapnout, vypnout
Y: Ano, u otevřeného obličeje
R: Není to ta osoba, u otevřeného obličeje
Shift P: Nakreslit obličej
```

Když klávesou <kbd>P</kbd> obličeje zapnete a žádné nelze ukázat, oznámení vysvětlí proč. Buď žádný štítek osoby nemá zapnuté **Rozpoznávat podle obličeje**, a pak nabídne **Otevřít osoby ve Správci štítků**, nebo obrázek není fotografie. Nastavení se změní i tak, takže se rámečky ukážou, jakmile se obličeje vyhledají.

> **Tip**
> **Najít obrázky s tímto obličejem** v nabídce obličeje vypíše fotografie s podobným obličejem, nejpodobnější jako první. Nepotřebuje k tomu štítek a nic neukládá.

Každý nalezený obličej, podle osob i ve skupinách, je na kartě **Lidé**. **Zobrazit všech 12 obličejů** pod **Použité obličeje** ji otevře u osoby a **Všechny obličeje** v nabídce obličeje ji otevře u toho obličeje.

## Opravte, co se našlo

Modely někdy najdou obličej tam, kde žádný není, třeba potisk na tričku, nebo naopak obličej, který tam opravdu je, přehlédnou.

- **Není obličej**: stiskněte řádek obličeje nebo jeho rámeček a zvolte **Není obličej**, poslední řádek jeho nabídky. Rámeček i řádek hned zmizí a obličej se už nikdy neporovná ani nepoužije jako příklad. Část pak ukáže, kolik obličejů je takto označeno. **Zobrazit** je vypíše a **Je to obličej** odpověď vezme zpět.
- **Nakreslit obličej**: stiskněte **Nakreslit obličej** na konci části nebo <kbd>Shift</kbd>+<kbd>P</kbd> a táhněte rámeček kolem obličeje na obrázku. Když tlačítko pustíte, otevře se nabídka obličeje. Zvolte **To je…** a řekněte, kdo to je, nebo stiskněte <kbd>Esc</kbd> a rámeček odeberte. Každá strana rámečku musí mít aspoň 40 pixelů fotografie. Aplikace v rámečku hledá oči, nos a ústa, a když je nenajde, řádek upozorní, že shoda může být slabší.

Obojí je jeden krok zpět. Obličeje lze kreslit jen na fotografie.

## Related

- [Odpovědi na navržené štítky v Kontrole](review.md)
- [Pojmenování lidí na vašich fotografiích](faces-view.md)
- [Vrátit zpět a znovu](undo.md)
