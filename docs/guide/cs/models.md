---
id: guide.models
title: Modely a balíček GPU
chapter: Modely a popisy
lead: Modely, které hledají podobné obrázky, navrhují štítky, popisují obrázky a rozpoznávají obličeje, běží na vaší vlastní grafické kartě. Sami vyberete, které stáhnout, a u každého si nejdřív přečtete licenci.
version: 0.1.0
minutes: 5
screens: [boards 45, 46, 84, 99]
translatedFrom: b831aa08dd7c4700591339de18c6cbfed3d8413c71899027c999be75e019b8a2
---

# Modely a balíček GPU

Procházení, hledání, vlastní štítky a duplikáty žádný model nepotřebují. Všechno ostatní, co aplikace s vašimi obrázky dělá, obstarávají modely: malé programy, které si každý obrázek prohlédnou. Běží na vaší grafické kartě NVIDIA, na tomto počítači, a nic se nestáhne, dokud o to nepožádáte.

## K čemu který účel slouží

Otevřete **Nástroje** a zvolte **Modely**, nebo otevřete **Nastavení** a zvolte **Modely**. Nahoře uvidíte grafickou kartu, balíček GPU, modelový server a složku modelů. Pod nimi má každý účel svou kartu, která říká, co vám dává, co čeká, dokud ho nemáte, a v jakém je právě stavu.

![Modely: pruh balíčku GPU, grafická karta, balíček GPU, modelový server a složka modelů, pod nimi každý účel, zatím žádný s modelem.](../img/cs/models-page.png)

- **Hledání obrázků**: **Podobnost obrázků** čte, co který obrázek zobrazuje. Potřebují ji hledání podobných, skupiny podobných, štítky z příkladů i hledání podle věty.
- **Označování štítky**: **Štítkovací model umění** navrhuje štítky, postavy a série, **Štítkovací model fotografií** funguje jen na fotografiích. Na jejich návrhy odpovídáte na kartě **Kontrola**.
- **Popis obrázků**: **Popisovací model** napíše o každém obrázku několik vět.
- **Hledání podle významu**: **Textový model** čte tyto popisy, takže obrázky najdete větou, která odpovídá tomu, co v nich stojí.
- **Obličeje**: **Hledá obličeje** a **Rozpoznává obličeje** poznají na fotografiích osobu, kterou jste označili štítkem, podle obličeje.

Každá role má jeden aktivní model. Model označený **Doporučeno** je první volba, ostatní najdete v části **Další možnosti**.

## Stáhněte balíček GPU a model

Modely běží na grafické kartě přes balíček GPU. Potřebujete ho jednou, před prvním modelem.

1. Stiskněte **Stáhnout balíček GPU** v pruhu nahoře, nebo **Přijmout a stáhnout** u některého modelu. Když začnete modelem, aplikace si o balíček řekne spolu s ním.
2. V dialogu stiskněte **Přečíst licenci** a přečtěte si ji.
3. Stiskněte **Přijmout a stáhnout**.

Stahování probíhá jedno po druhém. U řádku vidíte, kolik je hotovo a kolik času zbývá, a najdete tam **Pozastavit** a **Pokračovat**. Každý soubor se před použitím ověří a model se pak vyzkouší na referenčních obrázcích. Jakmile je **Aktivní**, začne pracovat na pozadí a ve frontě uvidíte jeho postup.

Chcete-li pro roli použít jiný model, stáhněte ho, u jeho řádku stiskněte **Aktivovat** a pak **Přepnout**. Všechny obrázky se pro nový model na pozadí přečtou znovu a předchozí model pracuje, dokud to není hotové.

> **Caution: přijetí licence si aplikace pamatuje**
> Když licenci přijmete, uloží se spolu s tím, co je nainstalováno. Přečtěte si ji, než ji přijmete.

Na počítači bez připojení k internetu použijte u řádku modelu **Odkud soubory jsou**: uvádí každý soubor s repozitářem a commitem, odkud pochází, jeho velikost a SHA-256. **Kopírovat adresy** vám dá každý soubor s jeho velikostí a SHA-256. Vložte soubory do uvedené složky a stiskněte **Přijmout a stáhnout**; soubory, které už jsou na místě, se použijí tak, jak jsou.

## Co funguje bez karty NVIDIA

Bez grafické karty NVIDIA uvidíte v části **Modely** zprávu **Funkce modelů jsou vypnuté.** Procházení, hledání, ruční štítky a duplikáty fungují jako obvykle. Hledání podobných dál funguje podle rozvržení a popisy přes váš vlastní modelový server, o kterém píšeme níže. Návrhy štítků podle obrázků, hledání podle toho, co ukazují, i hledání podobných podle obsahu, skupiny podobných a obličeje čekají.

Pokud kartu máte, ale ona nebo její ovladač je příliš starý, stránka řekne, co z toho, a co je potřeba. Po aktualizaci ovladače stiskněte **Zkontrolovat znovu**.

## Přesuňte složku modelů

Modely jsou uložené vedle aplikace, dokud nezvolíte jinou složku. Mohou zabrat i několik gigabajtů.

1. Na kartě **Složka modelů** stiskněte **Změnit**.
2. Vyberte novou složku.
3. Stiskněte **Přesunout**, pokud je na stejné jednotce, nebo **Zkopírovat a přesunout**, pokud je na jiné.

Během přesunu můžete dál procházet, ale práce modelů počká, dokud nebude hotovo. Každý soubor se na novém místě ověří dřív, než ho aplikace použije. Když se kopírování na jinou jednotku přeruší, vyberte stejnou složku znovu a bude pokračovat tam, kde skončilo.

## Použijte vlastní modelový server

Popisovací a textový model běží v modelovém serveru. Ve výchozím stavu ho aplikace spouští za vás. Zapne se, když je co dělat, a minutu poté se zase vypne, čímž znovu uvolní paměť karty.

Pokud už na tomto počítači provozujete server s rozhraním OpenAI API, můžete použít ten:

1. V části **Popis obrázků** najděte **Modelový server** a zvolte **Vlastní server**.
2. Zadejte jeho adresu, například `127.0.0.1:8080`, a stiskněte **Zkontrolovat**.
3. Pokud server vyžaduje klíč, zadejte ho a stiskněte **Uložit klíč**.

Když server odpoví, karta ukáže **Odpovídá** a seznam jeho modelů. Aplikace váš server nikdy nespouští ani nezastavuje a přijme jen adresu na tomto počítači.

Dokud je nastaven váš vlastní server, přidání popisovacího nebo textového modelu nic nestahuje, protože váš server má vlastní kopii; aplikace jen zkontroluje, že tam model je. Pokud se později vrátíte k serveru aplikace, takový model se zastaví se stavem **Zastaveno: váš modelový server už není nastaven** a **Pokračovat** stáhne jeho soubory.

## Related

- [Popisy](descriptions.md)
- [Práce na pozadí a fronta](queue.md)
- [Soukromí](privacy.md)
