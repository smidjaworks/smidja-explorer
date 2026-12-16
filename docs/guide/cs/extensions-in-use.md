---
id: guide.extensions-in-use
title: Používání rozšíření
chapter: Rozšíření
lead: Spusťte příkaz rozšíření, s kontrolou mrtvých odkazů jako příkladem. Vypněte jedno nebo všechna rozšíření, udržujte je aktuální, zjistěte, co se stane, když některé selže, a podívejte se, co které dostalo.
version: 0.1.0
minutes: 5
screens: [boards 189, 191, 193, 195, 210, 226]
translatedFrom: 2286745e439058021fae49bc2daf6ff1c5ebb37eef9cefb6b938931a3544fab2
---

# Používání rozšíření

Když je rozšíření přidané a zapnuté, jeho příkazy najdete ve svých nabídkách a jeho práci ve frontě. Jako příklad tu slouží kontrola mrtvých odkazů: najde obrázky, jejichž stránka zmizela, abyste si stihli najít jinou kopii.

## Zkontrolujte odkazy ve složce

> **Note**
> Kontrola mrtvých odkazů zatím nevyšla. Tato část popisuje, jak bude fungovat; příkazy ostatních rozšíření, která přidáte, najdete ve svých nabídkách na stejném místě.

Kontrola mrtvých odkazů projde adresy, odkud jsou vaše obrázky uložené, a u každého webu se zeptá, jestli stránka pořád existuje. Žádá o údaje o souborech a jejich zdroje, o přidávání štítků a o příkaz. Běží v Dockeru, takže nejdřív spusťte Docker Desktop.

1. Klikněte pravým tlačítkem na složku, nebo vyberte několik obrázků a klikněte pravým tlačítkem na jeden z nich.
2. Zvolte **Rozšíření**, pak Kontrola mrtvých odkazů a pak Zkontrolovat odkazy.
3. Až skončí, oznámení řekne, kolik obrázků označila štítkem „mrtvý odkaz“.

Během práce ukazuje fronta, kolik odkazů už zkontrolovala. Štítky jsou jeden krok, takže je <kbd>Ctrl</kbd>+<kbd>Z</kbd> všechny zase odebere. Web, který neodpovídá nebo je pomalý, se za nefunkční nepočítá; jen ten, který řekne, že stránka zmizela.

## Vypněte jedno rozšíření, nebo všechna

Na kartě **Rozšíření** jsou v části **Nainstalovaná** všechna s přepínačem, s tím, kde se ukazují a kdy byla naposledy použita. Přepínač rozšíření vypne: jeho program se ukončí a jeho příkazy a panely zmizí. Co našlo, zůstane. Jeho stránka, kterou otevře **Otevřít**, má stejný přepínač nahoře.

**Rozšíření zapnuta** v **Nastavení** › **Rozšíření** (nebo **Nastavení rozšíření** dole ve sloupci karty) vypne všechna rozšíření najednou. Když je znovu zapnete, vrátí se ta, která byla zapnutá.

Pokud chcete rozšíření odstranit natrvalo, stiskněte na jeho stránce **Odebrat…**. Zeptá se, jestli si ponechat, co rozšíření našlo.

## Udržujte je aktuální

Rozšíření nainstalované ze zdroje dostává aktualizace z téhož zdroje a nic se neaktualizuje, dokud nesouhlasíte.

1. Na kartě **Rozšíření** zvolte **Aktualizace** a stiskněte **Zkontrolovat**.
2. Pokud má verze poznámky k vydání, přečtete si je po stisknutí **Co se změnilo**.
3. Stiskněte **Zkontrolovat…** a uvidíte jen to, co je nové, například oprávnění, o které rozšíření dřív nežádalo. Pak souhlaste. **Posoudit vše…** to udělá pro všechna najednou.

Má-li aplikace hledat sama, zapněte **Hledat aktualizace rozšíření jednou denně** v **Nastavení** › **Rozšíření**. Rozšíření přidané ze souboru aktualizujete tak, že stejným způsobem přidáte novější soubor.

Když zdroj některou verzi stáhne, protože s ní není něco v pořádku, aplikace rozšíření vypne a označí ho **Odvoláno**, s důvodem, který zdroj uvádí.

## Když rozšíření selže

Řádek rozšíření v seznamu řekne, co je špatně, a jeho stránka řekne víc:

```props
Nedostupné: Program se spustil, ale neodpovídá. Jeho panely to řeknou a nabídnou Zkusit znovu; práce na pozadí to zkusí později sama.
Vypnuto po 3 selháních: Tři neúspěšná volání během minuty ho vypnou a objeví se upozornění. Otevřít ukáže jeho stránku a poslední volání; Znovu zapnout, až se na to podíváte.
Změněno na disku: Jeho program nebo soubory nejsou ty, které jste odsouhlasili. Zůstane vypnuté, dokud ho znovu neprojdete.
Žádá o víc: Nová verze chce oprávnění, které jste nedali. Běží s tím, co jste dali, dokud ho neprojdete.
Něco potřebuje: Chybí program, na kterém běží; řádek řekne který a kde ho získat.
```

Pokud se aplikace zavřela, zatímco čekala na rozšíření, upozornění při příštím spuštění to rozšíření jmenuje a zeptá se, jestli rozšíření pro jistotu vypnout: stiskněte **Vypnout rozšíření**, nebo **Nechat zapnutá**.

Stránka každého rozšíření má také část **Kontrola**: zavolá rozšíření tak, jako by to udělala aplikace, jen s vymyšlenými soubory, a vypíše každou kontrolu s tím, jestli prošla. Nic z jeho odpovědí se do vaší knihovny nezapíše.

## Podívejte se, co bylo odesláno

Aplikace s rozšířeními mluví jen uvnitř tohoto počítače a při každém volání ověřuje, že adresa je místní. Zaznamenává, co předala:

- Stránka rozšíření vypisuje v části **Činnost** jeho posledních 20 volání. Každé volání je řádek v `logs\extensions.jsonl` v datové složce a co píše jeho program, je v `logs\extensions\<id>.log`.
- V panelu informací prohlížeče ukazuje **Odesláno**, co rozšíření z daného obrázku dostalo a kdy.

> **Caution: co rozšíření dělá na internetu, je jeho věc**
> Rozšíření může samo používat internet, jako se kontrola mrtvých odkazů ptá každého webu na jeho stránku. Aplikace to nevidí. Služby, které uvádí v přehledu, jsou podle jeho vlastních slov.

## Z příkazového řádku

Rozšíření přepíná i `smidja`, dokonce když je okno zavřené nebo se nespustí:

```props
smidja extensions list: Každé rozšíření s ID, jestli je zapnuté, jestli jeho nástroj odpovídá, s verzí, názvem a umístěním
smidja extensions off <id>: Vypne toto rozšíření
smidja extensions on <id>: Znovu ho zapne
smidja extensions off: Vypne najednou všechna rozšíření; smidja extensions on je zase zapne
```

## Related

- [Přidání rozšíření](extensions.md)
- [Příkazový řádek smidja](command-line.md)
- [Práce na pozadí a fronta](queue.md)
