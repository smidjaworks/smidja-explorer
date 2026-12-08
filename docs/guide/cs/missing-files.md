---
id: guide.missing-files
title: Chybějící soubory
chapter: Třídění
lead: Když soubor ve složce knihovny přesunete, přejmenujete nebo odstraníte mimo aplikaci, aplikace si jeho štítky a poznámky ponechá, dokud nerozhodnete. Soubor, který se vrátí, je najde znovu.
version: 0.1.0
minutes: 3
screens: [boards 18, 36]
translatedFrom: 24465b8a675de1fb43b3a60c16db29b36a28069914b1c10ea02d5b2ebf4bb542
---

# Chybějící soubory

Aplikace zná každý soubor ve složkách knihovny i s jeho štítky, poznámkou a zdroji. Když soubor přesunete, přejmenujete nebo odstraníte v Průzkumníkovi nebo v jiném programu, aplikace ho už nenajde tam, kde byl. Hned na něj ale nezapomene: soubor se objeví mezi chybějícími a vše, co se o něm ví, zůstane zachováno, dokud ho neodeberete.

## Proč soubor chybí

1. V postranním panelu pod **K roztřídění** stiskněte **Chybějící soubory**. Řádek je vidět, jen když nějaké soubory chybí, a ukazuje jejich počet.
2. Projděte seznam: u každého souboru je název, **Původní umístění**, **Naposledy viděn** a velikost.

Seznam se otevře přes složku, ve které jste byli. Řádek nad ním říká, kolik souborů už není tam, kde bylo. Zpět ke složce se dostanete křížkem u **Chybějící soubory** na panelu nástrojů, **Znovu zobrazit složku**. Seznam otevřete i z nabídky **Nástroje**.

Soubor chybí, když byl mimo aplikaci přesunut, přejmenován nebo odstraněn. Složka knihovny na odpojeném disku je jiný případ: její soubory se jako chybějící neoznačí a po připojení disku jsou zase na místě.

> **Tip**
> Kdykoli to jde, přesouvejte a přejmenovávejte soubory přímo v aplikaci: štítky pak jednoduše jdou s nimi a nic nechybí.

## Soubor, který se vrátil nebo přesunul

Když se chybějící soubor znovu objeví ve složce knihovny, pod starým názvem nebo pod novým, aplikace ho pozná podle obsahu a vrátí mu štítky, poznámku i zdroje. Nemusíte nic dělat.

Někdy se objeví soubor, který odpovídá více chybějícím souborům, třeba dvěma kopiím jednoho obrázku, které zmizely obě. Pak to řekne pruh nad seznamem a štítky zůstanou, kde jsou, dokud si nevyberete:

1. V pruhu stiskněte **Vybrat**.
2. Pod otázkou **Který chybějící soubor to je?** vyberte chybějící soubor, kterým je.
3. Stiskněte **Je to vybraný soubor**, nebo **Žádný z nich: ponechat jako nový soubor**.

Chcete-li vrácené soubory vyhledat hned a nečekat, stiskněte **Podívat se znovu**.

## Odeberte záznamy

Když víte, že je soubor pryč nadobro, odeberte to, co o něm knihovna ví.

1. V seznamu vyberte soubory: kliknutí vybere jeden, <kbd>Ctrl</kbd> a kliknutí jeden přidá. **Vybrat všech 12** vybere všechny chybějící soubory.
2. Stiskněte **Odebrat z knihovny**.
3. V dotazu potvrďte tlačítkem **Odebrat z knihovny**.

Odeberou se jen záznamy: soubory na disku, ať jsou kdekoli, zůstanou beze změny.

> **Caution: odebrání nelze vrátit zpět**
> Štítky, poznámky a zdroje odebraných souborů zmizí s nimi. Pokud se soubor později znovu objeví, vrátí se jako nový soubor bez nich.

## Related

- [Složky knihovny a ostatní složky](library-folders.md)
- [Kopírování, přesouvání a přejmenování](file-operations.md)
- [Zdroje, weby a dávky](sources.md)
