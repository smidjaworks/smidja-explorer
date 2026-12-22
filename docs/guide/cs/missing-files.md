---
id: guide.missing-files
title: Chybějící soubory
chapter: Třídění
lead: Když soubor ve složce knihovny přesunete, přejmenujete nebo odstraníte mimo aplikaci, aplikace si jeho štítky a poznámky ponechá, dokud nerozhodnete, co s nimi. Když se soubor vrátí, dostane je zpět.
version: 0.1.0
minutes: 3
screens: [boards 18, 36]
translatedFrom: f5b731458a6ce766747aaca0d8ba407d6a3e5b7042832f40c37272df25249fd7
---

# Chybějící soubory

Aplikace zná každý soubor ve složkách knihovny i s jeho štítky, poznámkou a zdroji. Když soubor přesunete, přejmenujete nebo odstraníte v Průzkumníkovi nebo v jiném programu, aplikace ho už nenajde tam, kde byl. Hned na něj ale nezapomene. Soubor se objeví mezi chybějícími a vše, co o něm aplikace ví, zůstane zachováno, dokud ho neodeberete.

## Proč soubor chybí

1. V postranním panelu pod **K roztřídění** stiskněte **Chybějící soubory**. Tento řádek se objeví, jen když nějaké soubory chybí, a ukazuje jejich počet.
2. Projděte seznam. U každého souboru je název, **Původní umístění**, **Naposledy viděn** a velikost.

Seznam se otevře přes složku, ve které jste byli, a řádek nad ním říká, kolik souborů už není tam, kde bylo. Zpět ke složce se dostanete křížkem u **Chybějící soubory** na panelu nástrojů (**Znovu zobrazit složku**). Seznam můžete otevřít také z nabídky **Nástroje**.

![Chybějící soubory: dva soubory, které už nejsou tam, kde byly, pod složkami, ve kterých byly.](../img/cs/missing-files.png)

Soubor se považuje za chybějící, když byl mimo aplikaci přesunut, přejmenován nebo odstraněn. Složka knihovny na odpojeném disku je jiný případ. Její soubory se jako chybějící neoznačí a jakmile disk znovu připojíte, jsou zase na místě.

> **Tip**
> Kdykoli to jde, přesouvejte a přejmenovávejte soubory přímo v aplikaci. Štítky pak jednoduše jdou s nimi a nic se neztratí.

## Soubor, který se vrátil nebo přesunul

Když se chybějící soubor znovu objeví ve složce knihovny, pod starým názvem nebo pod novým, aplikace ho pozná podle obsahu a vrátí mu štítky, poznámku i zdroje. Nemusíte nic dělat.

Někdy se objeví soubor, který odpovídá více chybějícím souborům, třeba když zmizely obě kopie jednoho obrázku. Pruh nad seznamem vás na to upozorní a štítky zůstanou, kde jsou, dokud si nevyberete:

1. V pruhu stiskněte **Vybrat**.
2. Pod otázkou **Který chybějící soubor to je?** vyberte chybějící soubor, kterému odpovídá.
3. Stiskněte **Je to vybraný soubor**, nebo **Žádný z nich: ponechat jako nový soubor**.

Chcete-li vrácené soubory vyhledat hned a nečekat, stiskněte **Podívat se znovu**.

## Odeberte záznamy

Když víte, že je soubor pryč nadobro, odeberte to, co o něm knihovna ví.

1. V seznamu vyberte soubory. Kliknutím vyberete jeden, <kbd>Ctrl</kbd>+kliknutím jeden přidáte. **Vybrat všech 12** vybere všechny chybějící soubory.
2. Stiskněte **Odebrat z knihovny**.
3. V dotazu potvrďte tlačítkem, například **Odebrat 12 z knihovny**.

Odeberou se jen záznamy. Soubory na disku, ať jsou kdekoli, zůstanou beze změny.

> **Caution: odebrání nelze vrátit zpět**
> Štítky, poznámky a zdroje odebraných souborů zmizí s nimi. Pokud se soubor později znovu objeví, vrátí se jako nový soubor bez nich.

## Related

- [Složky knihovny a ostatní složky](library-folders.md)
- [Kopírování, přesouvání a přejmenování](file-operations.md)
- [Zdroje, weby a dávky](sources.md)
