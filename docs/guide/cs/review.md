---
id: guide.review
title: Odpovědi na navržené štítky v Kontrole
chapter: Štítky a kontrola
lead: Aplikace navrhuje štítky pro obrázky ve složkách knihovny. V Kontrole je potvrdíte nebo odmítnete, u mnoha souborů najednou, a uvidíte, odkud se který návrh vzal.
version: 0.1.0
minutes: 5
screens: [boards 4, 39, 60, 92]
translatedFrom: 5ff48c94904fa55d829f8fbb16e076b3b1ba59dc7ed25c57df781957ed98f1c0
---

# Odpovědi na navržené štítky v Kontrole

Aplikace navrhuje štítky podle toho, co najde u souborů a v nich: v doprovodných souborech, klíčových slovech, názvech souborů a záznamech o stahování. Se štítkovacím modelem navrhuje štítky i podle toho, co je na obrázku. Návrh se vaším štítkem stane, až když ho potvrdíte. Návrhy vznikají jen pro soubory ve složkách knihovny.

## Zapněte návrhy podle obrázků

Bez štítkovacího modelu navrhuje štítky jen to, co je u souborů a v nich. Kontrola pak ukazuje **Nic ke kontrole** s vysvětlením a tlačítko **Otevřít Modely** vás přenese k modelům.

1. Otevřete **Nástroje** a zvolte **Modely**.
2. V části **Označování štítky** najděte **Štítkovací model umění**, přečtěte si jeho licenci a stiskněte **Přijmout a stáhnout**.
3. Poprvé si aplikace řekne o **Balíček GPU**, se kterým modely běží na grafické kartě. Stiskněte **Stáhnout balíček GPU**.

Jakmile je model nainstalovaný, práce na pozadí začne číst vaše obrázky a nové návrhy průběžně přibývají v Kontrole. Pro fotografie stejným způsobem přidejte **Štítkovací model fotografií**.

> **Note**
> Modely běží ve vašem počítači, na grafické kartě NVIDIA. Žádný obrázek se nikam neposílá.

## Potvrzujte a odmítejte klávesami

1. V postranním panelu pod **K roztřídění** stiskněte **Ke kontrole**, nebo otevřete **Nástroje** a zvolte **Kontrola**, nebo stiskněte <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>R</kbd>.
2. Nahoře zvolte, co chcete kontrolovat: **Navrženo 12**, **Nejisté 4**, **Rozpory 2**, **Nové názvy 7** nebo **Zkontrolovat znovu 1**. U každé volby je počet toho, co čeká.
3. V seznamu vlevo vyberte štítek. Uprostřed se ukážou jeho soubory a u každého, jak moc si je aplikace jistá.
4. Zrušte zaškrtnutí u souborů, které štítek nemají: kliknutím na zaškrtávátko, nebo klávesou <kbd>Mezerník</kbd> u souboru pod kurzorem.
5. Stiskněte **Potvrdit zaškrtnuté (9)**, nebo <kbd>A</kbd>. Chcete-li u zaškrtnutých souborů odpovědět ne, stiskněte **Odmítnout zaškrtnuté (9)**, nebo <kbd>R</kbd>.

Soubory návrhu jsou na začátku zaškrtnuté, soubory **Nejisté** ne. Klávesy působí jen na zaškrtnuté soubory: ostatní zůstanou, jak byly, a kolik jich je, říká řádek vedle **Vše (12)**. Když u štítku už nezbývá nic k odpovědi, vybere se další, takže seznam projdete jen klávesnicí.

```keys
Mezerník: Zaškrtnout nebo zrušit zaškrtnutí
Shift Kliknutí: Zaškrtnout nebo zrušit zaškrtnutí souvislé řady
Shift Šipky: Zaškrtnout řadu šipkami
Ctrl A: Zaškrtnout vše
A: Potvrdit zaškrtnuté
R: Odmítnout zaškrtnuté
J K: Další nebo předchozí štítek
Enter: Otevřít soubor
```

> **Caution: odpovědi si aplikace pamatuje**
> Odmítnutý štítek se u daného souboru znovu nenavrhne a vaše odpovědi jsou příklady, ze kterých se aplikace štítek učí. Pokud jste odpověděli omylem, stiskněte <kbd>Ctrl</kbd>+<kbd>Z</kbd>: každou odpověď vrátíte zpět jako jeden krok, ať se týká kolika souborů chce.

## Odpovídejte z prohlížeče

Dvojitým kliknutím na soubor nebo klávesou <kbd>Enter</kbd> si ho prohlédnete v plné velikosti. Část panelu **V Kontrole** odpovídá jen pro zobrazený obrázek: **Potvrdit** nebo <kbd>A</kbd>, **Odmítnout** nebo <kbd>R</kbd>; u rozporu **Je to …** klávesami <kbd>1</kbd> a <kbd>2</kbd>. Část pak řekne **Potvrzeno** nebo **Odmítnuto** a obrázek zůstane; <kbd>Šipka vpravo</kbd> ukáže další a <kbd>Ctrl</kbd>+<kbd>Z</kbd> odpověď vrátí. V prohlížeči otevřeném z Kontroly <kbd>R</kbd> odmítá, místo aby obrázek otočilo; **Otočit doprava** na jeho liště ho otočí dál. Nové názvy a Zkontrolovat znovu tam zůstávají jen pro čtení.

## Podívejte se, odkud se návrh vzal

Nad soubory vypisuje **Nalezeno v** zdroje, ze kterých štítek pochází, a u každého počet souborů. Filtr **Nalezeno v** nad seznamem ukáže jen štítky z jednoho zdroje, třeba z klíčového slova v souboru nebo ze štítkovacího modelu.

Vpravo **U tohoto souboru** vypisuje vše, co čeká u souboru pod kurzorem. Pod tím **Proč** s názvem štítku uvádí každý zdroj, jak moc si byl jistý a jak se to sečetlo. **Potvrdit navržené (3)** potvrdí vše navržené u tohoto jednoho souboru, **Otevřít v prohlížeči** ho otevře.

V prohlížeči ukazuje část panelu se štítky u otevřeného obrázku **Navrženo** a **Nejisté**. Klikněte na navržený štítek pravým tlačítkem a zvolte **Potvrdit**, **Odmítnout** nebo **Proč**, případně stiskněte **Zobrazit proč**. **Zkontrolovat tento soubor** otevře soubor v Kontrole.

## Odpovězte na rozpory

Rozpor znamená, že se dva zdroje neshodují, třeba u jednoho obrázku navrhují dvě různé postavy.

1. Nahoře zvolte **Rozpory** a v seznamu vyberte rozpor.
2. Zaškrtněte soubory, na které chcete odpovědět. Na začátku není zaškrtnuté nic.
3. Stiskněte **Je to Mira: zaškrtnuté (3)**, nebo druhou možnost, nebo **Ani jeden: zaškrtnuté (3)**.

První a druhou možnost zvolíte také klávesami 1 a 2 v číselné řadě. Aplikace čte místo klávesy, takže fungují s jakýmkoli rozložením klávesnice; na české klávesnici jsou to klávesy + a ě.

## Odpovězte na nové názvy

Nový název je název, který souboru dal doprovodný soubor, klíčové slovo nebo web a který neodpovídá žádnému z vašich štítků. Nahoře zvolte **Nové názvy** a v seznamu vyberte název. Panel uvádí, kde byl nalezen a jakého druhu se zdá být.

- **Vytvořit štítek** z něj udělá štítek druhu zvoleného v poli **Druh** a všem souborům s tímto názvem se štítek navrhne.
- **Jiný název pro…** z něj udělá jiný název některého z vašich štítků, takže od té doby najde ten štítek.
- **Není štítek** název ignoruje u všech souborů.
- **Později** ho zatím nechá být.

Chcete-li odpovědět na více názvů najednou, vyberte je klávesou <kbd>Ctrl</kbd> a kliknutím a stiskněte **Vytvořit 3 štítky podle jejich druhů** nebo **Nejsou štítky**.

**Zkontrolovat znovu** vypisuje štítky potvrzené přes jiný název, ze kterého se mezitím stal samostatný štítek. Zaškrtněte soubory, kterým má zůstat, a stiskněte **Ponechat u zaškrtnutých (2)**, nebo **Odebrat u zaškrtnutých (2)**.

## Related

- [Ruční přidávání štítků](tags-by-hand.md)
- [Pořádek ve štítcích](tag-manager.md)
- [Modely a balíček GPU](models.md)
