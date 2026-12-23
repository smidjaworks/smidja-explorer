// The Czech texts that differ on Linux (ADR 0030): only the keys of cs.ts
// that name a thing of Windows's (Průzkumník, koš Windows, a drive letter,
// a program's .exe, WebView2, Tento počítač). "Koš" alone is the trash on
// Linux too and stays. On Linux each takes the place of cs.ts's text; every
// other key reads cs.ts. The same values and plural forms as cs.ts
// (linux.test.ts).

import { defineOverrides } from "../catalogue";

export const linuxCs = defineOverrides({
  "sidebar.thisPc": "Počítač",
  "sidebar.hide.pc": "Skrýt Počítač",
  "sidebar.show.pc": "Zobrazit Počítač",
  "sidebar.name.pc": "Počítač",
  "pins.menu.reveal": "Zobrazit ve správci souborů",
  "folder.empty.text":
    "Soubory, které sem přidáte, se zobrazí samy. Přetažením souborů ze správce souborů je sem zkopírujete; podržením klávesy Shift je přesunete.",
  "folder.empty.libraryText":
    "Soubory, které sem přidáte, se zobrazí samy. Přetažením souborů ze správce souborů je sem zkopírujete; podržením klávesy Shift je přesunete. Nebo sem zkopírujte složku obrázků se štítky, které zvolíte.",
  "folder.problem.folder_unreadable": "Systém nepovoluje čtení této složky",
  "dupes.footer": {
    one: "Zbývající {count} kopie se přesune do koše. Vrátit zpět (Ctrl+Z) ji vrátí i se štítky a poznámkou; obnovená z koše ručně se vrátí bez nich: zůstanou na ponechané kopii.",
    few: "Zbývající {count} kopie se přesunou do koše, jedna po druhé. Vrátit zpět (Ctrl+Z) je vrátí i se štítky a poznámkami; soubor obnovený z koše ručně se vrátí bez nich: zůstanou na ponechané kopii.",
    many: "{count} zbývající kopie se přesune do koše, jedna po druhé. Vrátit zpět (Ctrl+Z) je vrátí i se štítky a poznámkami; soubor obnovený z koše ručně se vrátí bez nich: zůstanou na ponechané kopii.",
    other:
      "Zbývajících {count} kopií se přesune do koše, jedna po druhé. Vrátit zpět (Ctrl+Z) je vrátí i se štítky a poznámkami; soubor obnovený z koše ručně se vrátí bez nich: zůstanou na ponechané kopii.",
  },
  "dupes.ask.body": {
    one: "Její štítky, poznámka a zdroje přejdou na kopii {name}. Vrátit zpět (Ctrl+Z) soubor vrátí i s nimi; obnovený z koše ručně se vrátí bez nich.",
    few: "Jejich štítky, poznámky a zdroje přejdou na kopii {name}. Vrátit zpět (Ctrl+Z) soubory vrátí i s nimi; obnovené z koše ručně se vrátí bez nich.",
    many: "Jejich štítky, poznámky a zdroje přejdou na kopii {name}. Vrátit zpět (Ctrl+Z) soubory vrátí i s nimi; obnovené z koše ručně se vrátí bez nich.",
    other:
      "Jejich štítky, poznámky a zdroje přejdou na kopii {name}. Vrátit zpět (Ctrl+Z) soubory vrátí i s nimi; obnovené z koše ručně se vrátí bez nich.",
  },
  "dupes.result.delete_failed": "Nepřesunuto: systém ji nemohl přesunout",
  "dupes.pick.binBody": {
    one: "Její štítky, poznámky a zdroje přejdou na kopii {name}. Vrátit zpět (Ctrl+Z) soubor vrátí i s nimi; obnovený z koše ručně se vrátí bez nich.",
    few: "Jejich štítky, poznámky a zdroje přejdou na kopii {name}. Vrátit zpět (Ctrl+Z) soubory vrátí i s nimi; obnovené z koše ručně se vrátí bez nich.",
    many: "Jejich štítky, poznámky a zdroje přejdou na kopii {name}. Vrátit zpět (Ctrl+Z) soubory vrátí i s nimi; obnovené z koše ručně se vrátí bez nich.",
    other:
      "Jejich štítky, poznámky a zdroje přejdou na kopii {name}. Vrátit zpět (Ctrl+Z) soubory vrátí i s nimi; obnovené z koše ručně se vrátí bez nich.",
  },
  "dupes.bin.body":
    "Její štítky, poznámka a zdroje přejdou na kopii {name}. Vrátit zpět (Ctrl+Z) soubor vrátí i s nimi; obnovený z koše ručně se vrátí bez nich.",
  "action.reveal": "Zobrazit ve správci souborů",
  "key.dragIn": "Přetažení ze správce souborů",
  "key.dragInMove": "Shift přetažení ze správce souborů",
  "viewer.failed.unreadable": "Možná ho má otevřený jiný program, nebo systém aplikaci přístup k němu nedovolí.",
  "help.lead.grid": "V mřížce souborů, s výběrem jako ve správci souborů.",
  "help.note":
    "V první verzi jsou klávesy pevně dané. Většina kláves pro soubory je stejná jako ve správcích souborů; Ctrl+E tu ukáže soubor ve správci souborů.",
  "help.reveal": "Zobrazit ve správci souborů",
  "delete.body":
    "Můžete je vrátit z koše. Jejich štítky a poznámky zůstanou zachovány a Vrátit zpět soubory vrátí i s nimi.",
  "settings.sidebar.hidden.hint":
    "Zaškrtnutím se oddíl znovu zobrazí na konci seznamu. Místa skrytého oddílu lze dál otevřít odjinud: složku z adresního řádku, jednotky z položky Počítač v cestě ke složce.",
  "settings.theme.system": "Podle systému",
  "settings.language.choice.system": "Podle systému",
  "settings.language.windows.same": "Systém používá jazyk {name}, a proto ho používá i aplikace.",
  "settings.language.windows.other":
    "Systém používá jazyk {name}, do kterého aplikace přeložená není, a proto je v angličtině.",
  "settings.language.windows.unknown": "Jazyk systému se nepodařilo zjistit, a proto je aplikace v angličtině.",
  "settings.window.startWithWindows": "Spouštět po přihlášení v oznamovací oblasti",
  "settings.window.tray":
    "Pokud aplikace běží dál, čeká u hodin a práce pokračuje; ukončíte ji položkou Ukončit v nabídce její ikony v oznamovací oblasti. Spouštění po přihlášení je vypnuté, dokud ho nezapnete.",
  "settings.allowDelete.how":
    "Když je zapnutá, klávesa Delete po dotazu přesune vybrané soubory do koše. Aplikace nikdy neodstraní soubor natrvalo a nikdy nevysype koš. Složky zde odstranit nelze.",
  "rename.problem.name_reserved": "Tento název si vyhrazuje systém",
  "transfer.clash.replaceNote":
    "Nahrazení přesune soubor ve složce do koše; když ho budete potřebovat, vrátíte ho odtud.",
  "transfer.code.denied": "Systém toto nepovoluje",
  "transfer.code.too_long": "Cesta by byla delší, než systém povoluje",
  "folderImport.undo.text":
    "Kopie se přesunou do koše a jejich štítky s nimi. Složky vytvořené importem se odeberou, jakmile budou prázdné. Složka {name}, ze které se importovalo, se nikdy nezměnila.",
  "error.path_not_full": "Zadejte úplnou cestu, například /home/jana/Obrázky",
  "error.reveal_failed": "Nelze zobrazit ve správci souborů: {detail}",
  "error.autostart_failed": "Systém nezměnil spouštění aplikace po přihlášení: {detail}",
  "error.open_too_long":
    "Systém neumí otevřít soubor s tak dlouhou cestou. Zobrazte ho ve správci souborů nebo ho přesuňte do kratší cesty",
  "error.rename_denied": "Systém nepovolil přejmenovat položku „{name}“.",
  "error.file_system": "Systém nepovolil čtení nebo změnu souboru. O který šlo, najdete v protokolu v datové složce.",
  "about.app.windows": "Systém",
  "about.app.webView": "WebKitGTK",
  "measured.figure.total_bytes": "Paměť od systému",
  "filelog.op.reveal": "Zobrazeno ve správci souborů",
  "filelog.err.not_recycled": "Systém to nepřesunul do koše",
  "filelog.err.not_restored": "Systém to neobnovil",
  "filelog.entry.reveal": "Zobrazit soubor ve správci souborů",
  "filelog.entry.revealFolder": "Zobrazit složku ve správci souborů",
  "undo.partly.why.failed": {
    one: "{turned}. Systém odmítl {count} soubor.",
    few: "{turned}. Systém odmítl {count} soubory.",
    many: "{turned}. Systém odmítl {count} souboru.",
    other: "{turned}. Systém odmítl {count} souborů.",
  },
  "undo.left.failed": "Systém odmítl",
  "exchange.showInExplorer": "Zobrazit ve správci souborů",
  "metafiles.reason.failed": "Systém zápis odmítl; důvod je v protokolu aplikace",
  "bg.gpu.source.counters":
    "Čteno každé 2 sekundy z čítačů systému. Pozastaví se při {hold} a více po dobu {window}; pokračuje po {wait} pod {quiet}.",
  "models.folder.reveal": "Zobrazit ve správci souborů",
  "models.about.llama-server-b12774":
    "Server llama.cpp, program, ve kterém běží popisovací a textový model, sestavený pro CUDA 13 v Linuxu: vydání b12774 (v1.1.0). Aplikace ho spouští jen na tomto počítači, jeden proces na model, spouští ho, když je práce, a zastavuje, když je hotová. Načítá cuBLAS z balíčku GPU, který potřebuje.",
  "models.action.showFiles": "Zobrazit ve správci souborů",
  "models.byHand.show": "Zobrazit ve správci souborů",
  "models.off.vc.body":
    "Chybí systémová knihovna, kterou modely potřebují ({files}). Nainstalujte ji správcem balíčků systému a pak to zkontrolujte znovu.",
  "toast.filesClipped.copy": {
    one: "Zkopírována {count} položka: vložte ji sem nebo ve správci souborů",
    few: "Zkopírovány {count} položky: vložte je sem nebo ve správci souborů",
    many: "Zkopírováno {count} položky: vložte je sem nebo ve správci souborů",
    other: "Zkopírováno {count} položek: vložte je sem nebo ve správci souborů",
  },
  "outside.popover.hint": "Přetáhněte ze správce souborů, nebo vložte z prohlížeče či snímku obrazovky pomocí Ctrl+V",
  "toast.hint.nothingToPaste":
    "Schránka neobsahuje soubory ani obrázek. Zkopírujte soubory tady nebo ve správci souborů, nebo je sem ze správce souborů přetáhněte.",
  "assistants.connect.missing": "V tomto sestavení není smidja vedle aplikace, takže se žádný program nemůže připojit.",
  "assistants.commandLine":
    "smidja je také váš vlastní nástroj pro příkazový řádek. Jeho příkazy, například smidja find a smidja tag add, zadáváte vy v terminálu: Přístup, Nástroje ani Nikdy neodesílat se na ně nevztahují, jen na smidja mcp.",
  "assistants.calls.reveal": "Zobrazit ve správci souborů",
  "ext.perm.file.sources.line": "Původ zaznamenaný u souboru, ustálené zdroje, údaje z doprovodných souborů",
});
