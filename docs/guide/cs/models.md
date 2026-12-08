---
id: guide.models
title: Modely a balíček GPU
chapter: Modely a popisy
lead: Modely, které hledají podobné obrázky, navrhují štítky, popisují obrázky a rozpoznávají obličeje, běží na vaší vlastní grafické kartě. Sami vyberete, které stáhnout, a u každého si nejdřív přečtete licenci.
version: 0.1.0
minutes: 5
screens: [boards 45, 46, 84, 99]
translatedFrom: 844ad2e6cdb3da7d56d7e7a1f8993e5b096e9e15810ab7f17812f096c4d93488
---

# Modely a balíček GPU

Procházení, hledání, vlastní štítky a duplikáty žádný model nepotřebují. Všechno ostatní, co aplikace s vašimi obrázky dělá, obstarávají modely: malé programy, které si každý obrázek prohlédnou. Běží na vaší grafické kartě NVIDIA, na tomto počítači, a nic se nestáhne, dokud o to nepožádáte.

## K čemu který účel slouží

Otevřete **Nástroje** a zvolte **Modely**, nebo otevřete **Nastavení** a zvolte **Modely**. Nahoře je grafická karta, balíček GPU, modelový server a složka modelů. Pod nimi má každý účel svou kartu: co dává, co bez něj čeká a v jakém je stavu.

![Modely: pruh balíčku GPU, grafická karta, balíček GPU, modelový server a složka modelů, pod nimi každý účel, zatím žádný s modelem.](../img/cs/models-page.png)

- **Hledání obrázků**: **Podobnost obrázků** čte, co který obrázek zobrazuje. Potřebuje ji hledání podobných, skupiny podobných, štítky z příkladů a hledání podle věty.
- **Označování štítky**: **Štítkovací model umění** navrhuje štítky, postavy a série, **Štítkovací model fotografií** běží jen na fotografiích. Na jejich návrhy odpovídáte na kartě **Kontrola**.
- **Popis obrázků**: **Popisovací model** napíše o každém obrázku několik vět.
- **Hledání podle významu**: **Textový model** čte tyto popisy, takže věta najde obrázky podle toho, co v nich stojí.
- **Obličeje**: **Hledá obličeje** a **Rozpoznává obličeje** poznají na fotografiích osobu, kterou jste označili štítkem, podle obličeje.

Každá role má jeden aktivní model. Model označený **Doporučeno** je první volba, ostatní najdete v části **Další možnosti**.

## Stáhněte balíček GPU a model

Modely běží na grafické kartě přes balíček GPU. Ten je potřeba jednou, před prvním modelem.

1. Stiskněte **Stáhnout balíček GPU** v pruhu nahoře, nebo **Přijmout a stáhnout** u některého modelu. O balíček si aplikace řekne s prvním modelem.
2. V dialogu stiskněte **Přečíst licenci** a přečtěte si ji.
3. Stiskněte **Přijmout a stáhnout**.

Stahuje se jedno po druhém; u řádku vidíte, kolik je hotovo a kolik času zbývá, a najdete tam **Pozastavit** a **Pokračovat**. Každý soubor se před použitím ověří a model se pak vyzkouší na referenčních obrázcích. Jakmile je **Aktivní**, začne jeho práce na pozadí a ve frontě uvidíte, jak daleko je.

Chcete-li v roli použít jiný model, stiskněte po jeho stažení u jeho řádku **Aktivovat** a pak **Přepnout**. Všechny obrázky se pro něj na pozadí přečtou znovu; do té doby pracuje ten předchozí.

> **Caution: přijetí licence si aplikace pamatuje**
> Přijatá licence se uloží spolu s tím, co je nainstalováno. Některé modely mají nekomerční licenci a jejich řádek to uvádí: přečtěte si ji, než ji přijmete.

Na počítači bez internetu použijte u řádku modelu **Získat soubory ručně**: **Kopírovat adresy** vám dá každý soubor s jeho velikostí a SHA-256. Vložte soubory do uvedené složky a stiskněte **Přijmout a stáhnout**; soubory, které už jsou na místě, se vezmou tak, jak jsou.

## Co funguje bez karty NVIDIA

Bez grafické karty NVIDIA uvidíte v části **Modely** zprávu **Funkce modelů jsou vypnuté.** Procházení, hledání, ruční štítky a duplikáty fungují jako dřív. Označování štítky, hledání podobných, skupiny podobných, popisy a obličeje čekají.

Pokud karta je, ale ovladač nebo karta je příliš stará, stránka řekne co a co je potřeba. Po aktualizaci ovladače stiskněte **Zkontrolovat znovu**.

## Přesuňte složku modelů

Modely jsou uložené vedle aplikace, dokud nezvolíte jinou složku. Mohou zabrat několik gigabajtů.

1. Na kartě **Složka modelů** stiskněte **Změnit**.
2. Vyberte novou složku.
3. Na stejné jednotce stiskněte **Přesunout**, na jiné **Zkopírovat a přesunout**.

Během přesunu můžete dál procházet; práce modelů počká, než bude hotovo. Každý soubor se na novém místě ověří dřív, než ho aplikace použije.

## Použijte vlastní modelový server

Popisovací a textový model běží v modelovém serveru. Ve výchozím stavu ho aplikace spouští sama: zapne ho, když je práce, a minutu poté ho zase vypne, aby se paměť karty uvolnila.

Pokud už na tomto počítači provozujete server s rozhraním OpenAI API, můžete použít ten:

1. V části **Popis obrázků** najděte **Modelový server** a zvolte **Vlastní server**.
2. Zadejte jeho adresu, například `127.0.0.1:8080`, a stiskněte **Zkontrolovat**.
3. Pokud server vyžaduje klíč, zadejte ho a stiskněte **Uložit klíč**.

Když server odpoví, uvidíte **Odpovídá** a seznam jeho modelů. Aplikace váš server nikdy nespouští ani nezastavuje. Přijme jen adresu na tomto počítači.

Dokud je nastaven váš vlastní server, popisovací ani textový model, který přidáte, nic nestahuje: váš server má vlastní kopii a aplikace model zkontroluje na něm. Pokud se později vrátíte k serveru aplikace, takový model se zastaví se stavem **Zastaveno: váš modelový server už není nastaven**; **Pokračovat** stáhne jeho soubory.

## Related

- [Popisy](descriptions.md)
- [Práce na pozadí a fronta](queue.md)
- [Soukromí](privacy.md)
