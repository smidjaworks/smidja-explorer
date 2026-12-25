; The installer's own words, in English and Czech (board 121, ADR 0058).
; NSIS's pages bring their own words from its language files; these are the
; texts the board replaces or adds. Czech follows frontend/src/i18n/cs-glossary.md.
; Every name has both languages: cmd/smidja-setup's TestInstallerScript checks it.

LangString welcomeText ${LANG_ENGLISH} "This installs ${INFO_PRODUCTNAME} for you only, without asking for an administrator.$\r$\n$\r$\nYour pictures are never changed by installing. The app keeps its library in a data folder of its own, $LOCALAPPDATA\reflib; you can move it later in Settings › Storage.$\r$\n$\r$\nClick Next to continue."
LangString welcomeText ${LANG_CZECH} "Aplikace ${INFO_PRODUCTNAME} se nainstaluje jen pro vás, bez oprávnění správce.$\r$\n$\r$\nInstalace vaše obrázky nikdy nemění. Aplikace má knihovnu ve vlastní datové složce $LOCALAPPDATA\reflib; později ji můžete přesunout v Nastavení › Úložiště.$\r$\n$\r$\nPokračujte kliknutím na Další."

LangString updateTitle ${LANG_ENGLISH} "Update ${INFO_PRODUCTNAME} to ${INFO_PRODUCTVERSION}"
LangString updateTitle ${LANG_CZECH} "Aktualizace aplikace ${INFO_PRODUCTNAME} na verzi ${INFO_PRODUCTVERSION}"

LangString updateText ${LANG_ENGLISH} "Version $InstalledVersion is installed in $INSTDIR. Setup replaces it there and keeps your choices.$\r$\n$\r$\nYour library is copied before the app updates it, at its next start."
LangString updateText ${LANG_CZECH} "Ve složce $INSTDIR je nainstalovaná verze $InstalledVersion. Instalátor ji tam nahradí a vaše volby ponechá.$\r$\n$\r$\nPři příštím spuštění aplikace se knihovna před aktualizací zkopíruje."

LangString updateButton ${LANG_ENGLISH} "Update"
LangString updateButton ${LANG_CZECH} "Aktualizovat"

LangString dirTop ${LANG_ENGLISH} "The program's files go here. Your library is kept in a data folder of its own and is not moved. Models you download later go into a models folder here, unless you choose another in the app."
LangString dirTop ${LANG_CZECH} "Sem se uloží soubory programu. Knihovna je ve vlastní datové složce a nepřesouvá se. Modely, které později stáhnete, se uloží do složky modelů zde, pokud v aplikaci nezvolíte jinou."

LangString compSubtitle ${LANG_ENGLISH} "Choose what Setup adds besides the program."
LangString compSubtitle ${LANG_CZECH} "Zvolte, co instalátor přidá kromě programu."

LangString secStart ${LANG_ENGLISH} "A shortcut in the Start menu"
LangString secStart ${LANG_CZECH} "Zástupce v nabídce Start"
LangString descStart ${LANG_ENGLISH} "It cannot be left out: it is how the uninstaller is found too."
LangString descStart ${LANG_CZECH} "Nelze ho vynechat: přes něj se najde i odinstalace."

LangString secDesktop ${LANG_ENGLISH} "A shortcut on the desktop"
LangString secDesktop ${LANG_CZECH} "Zástupce na ploše"
LangString descDesktop ${LANG_ENGLISH} "A shortcut to the app on your desktop."
LangString descDesktop ${LANG_CZECH} "Zástupce aplikace na vaší ploše."

LangString secAutostart ${LANG_ENGLISH} "Start with Windows, in the tray"
LangString secAutostart ${LANG_CZECH} "Spouštět s Windows, v oznamovací oblasti"
LangString descAutostart ${LANG_ENGLISH} "The same choice as in the app's Settings › Window and tray; change it there later."
LangString descAutostart ${LANG_CZECH} "Stejná volba jako v aplikaci v Nastavení › Okno a oznamovací oblast; později ji změníte tam."

LangString secPath ${LANG_ENGLISH} "smidja, the command line, on the PATH for you"
LangString secPath ${LANG_CZECH} "smidja, příkazový řádek, v proměnné PATH pro vás"
LangString descPath ${LANG_ENGLISH} "For smidja mcp and scripts."
LangString descPath ${LANG_CZECH} "Pro smidja mcp a skripty."

LangString runningText ${LANG_ENGLISH} "${INFO_PRODUCTNAME} is running, perhaps only in the tray. Setup asks it to close: it finishes what it is writing and quits.$\r$\n$\r$\nClose it and go on?"
LangString runningText ${LANG_CZECH} "Aplikace ${INFO_PRODUCTNAME} běží, možná jen v oznamovací oblasti. Instalátor ji požádá o zavření: dokončí, co právě zapisuje, a ukončí se.$\r$\n$\r$\nZavřít ji a pokračovat?"

LangString unRunningText ${LANG_ENGLISH} "${INFO_PRODUCTNAME} is running, perhaps only in the tray. The uninstaller asks it to close: it finishes what it is writing and quits.$\r$\n$\r$\nClose it and go on?"
LangString unRunningText ${LANG_CZECH} "Aplikace ${INFO_PRODUCTNAME} běží, možná jen v oznamovací oblasti. Odinstalace ji požádá o zavření: dokončí, co právě zapisuje, a ukončí se.$\r$\n$\r$\nZavřít ji a pokračovat?"

LangString notClosed ${LANG_ENGLISH} "${INFO_PRODUCTNAME} could not be closed within a minute. Quit it from the tray, then run Setup again."
LangString notClosed ${LANG_CZECH} "Aplikaci ${INFO_PRODUCTNAME} se nepodařilo zavřít do minuty. Ukončete ji z oznamovací oblasti a spusťte instalátor znovu."

LangString unNotClosed ${LANG_ENGLISH} "${INFO_PRODUCTNAME} could not be closed within a minute. Quit it from the tray, then uninstall again."
LangString unNotClosed ${LANG_CZECH} "Aplikaci ${INFO_PRODUCTNAME} se nepodařilo zavřít do minuty. Ukončete ji z oznamovací oblasti a spusťte odinstalaci znovu."

LangString unFilesHeld ${LANG_ENGLISH} "Another program still uses files of ${INFO_PRODUCTNAME}, perhaps an assistant that runs smidja. Nothing has been removed. Close it and try again."
LangString unFilesHeld ${LANG_CZECH} "Soubory aplikace ${INFO_PRODUCTNAME} stále používá jiný program, třeba asistent, který spouští smidja. Nic se zatím neodebralo. Zavřete ho a zkuste to znovu."

LangString newerInstalled ${LANG_ENGLISH} "Version $InstalledVersion is installed, which is newer than this one (${INFO_PRODUCTVERSION}). Setup stops and changes nothing."
LangString newerInstalled ${LANG_CZECH} "Je nainstalovaná verze $InstalledVersion, novější než tato (${INFO_PRODUCTVERSION}). Instalátor končí a nic nemění."

LangString noWebView ${LANG_ENGLISH} "Microsoft Edge WebView2, which the app draws its window with, was not found. Install it from Microsoft before the first start: https://go.microsoft.com/fwlink/p/?LinkId=2124703"
LangString noWebView ${LANG_CZECH} "Nenalezeno: Microsoft Edge WebView2, kterým aplikace kreslí své okno. Před prvním spuštěním ho nainstalujte od Microsoftu: https://go.microsoft.com/fwlink/p/?LinkId=2124703"

LangString finishTitle ${LANG_ENGLISH} "${INFO_PRODUCTNAME} is installed"
LangString finishTitle ${LANG_CZECH} "Aplikace ${INFO_PRODUCTNAME} je nainstalovaná"
LangString finishText ${LANG_ENGLISH} "It is in the Start menu. Your library is kept in $LOCALAPPDATA\reflib, unless you move it in Settings › Storage."
LangString finishText ${LANG_CZECH} "Najdete ji v nabídce Start. Knihovna se ukládá do složky $LOCALAPPDATA\reflib, pokud ji nepřesunete v Nastavení › Úložiště."
LangString finishRun ${LANG_ENGLISH} "Start ${INFO_PRODUCTNAME} now"
LangString finishRun ${LANG_CZECH} "Spustit ${INFO_PRODUCTNAME} hned"
LangString finishLicences ${LANG_ENGLISH} "Show the licences of the parts it ships"
LangString finishLicences ${LANG_CZECH} "Zobrazit licence součástí, které obsahuje"

LangString unTitle ${LANG_ENGLISH} "Uninstall ${INFO_PRODUCTNAME}"
LangString unTitle ${LANG_CZECH} "Odinstalace aplikace ${INFO_PRODUCTNAME}"
LangString unSubtitle ${LANG_ENGLISH} "Remove ${INFO_PRODUCTNAME} from your computer."
LangString unSubtitle ${LANG_CZECH} "Odebrání aplikace ${INFO_PRODUCTNAME} z počítače."
LangString unIntro ${LANG_ENGLISH} "The program is removed. Your pictures are never touched. Your library stays unless you tick it below, so installing again finds it as you left it."
LangString unIntro ${LANG_CZECH} "Program se odebere. Vašich obrázků se odinstalace nikdy nedotkne. Knihovna zůstane, pokud ji níže nezaškrtnete, takže ji nová instalace najde tak, jak jste ji nechali."
LangString unData ${LANG_ENGLISH} "Also remove the library: tags, answers, thumbnails, search data and logs ($DataSize)"
LangString unData ${LANG_CZECH} "Odebrat i knihovnu: štítky, odpovědi, náhledy, data pro hledání a protokoly ($DataSize)"
LangString unDataWhere ${LANG_ENGLISH} "The data folder $DataPath"
LangString unDataWhere ${LANG_CZECH} "Datová složka $DataPath"
LangString unModels ${LANG_ENGLISH} "Also remove the downloaded models and the GPU pack ($ModelsSize)"
LangString unModels ${LANG_CZECH} "Odebrat i stažené modely a balíček GPU ($ModelsSize)"
LangString unModelsWhere ${LANG_ENGLISH} "The models folder $ModelsPath; they can be downloaded again"
LangString unModelsWhere ${LANG_CZECH} "Složka modelů $ModelsPath; lze je stáhnout znovu"
LangString unConfirm ${LANG_ENGLISH} "Remove the library for good?$\r$\n$\r$\nIts tags, your answers to suggestions, collections and notes cannot be brought back, unless you have an export or a copy of the library in another folder. The library's files are deleted, not sent to the recycle bin ($DataSize).$\r$\n$\r$\nYes removes it; No keeps the library."
LangString unConfirm ${LANG_CZECH} "Odebrat knihovnu natrvalo?$\r$\n$\r$\nJejí štítky, vaše odpovědi na návrhy, kolekce a poznámky nepůjde obnovit, pokud nemáte export nebo kopii knihovny v jiné složce. Soubory knihovny se smažou, nepřesunou se do koše ($DataSize).$\r$\n$\r$\nAno ji odebere; Ne knihovnu ponechá."

LangString removedPath ${LANG_ENGLISH} "Removed: smidja from the PATH"
LangString removedPath ${LANG_CZECH} "Odebráno: smidja z proměnné PATH"
LangString removedAutostart ${LANG_ENGLISH} "Removed: start with Windows"
LangString removedAutostart ${LANG_CZECH} "Odebráno: spouštění s Windows"
LangString keptFolder ${LANG_ENGLISH} "Kept: $0"
LangString keptFolder ${LANG_CZECH} "Ponecháno: $0"
LangString keptLibrary ${LANG_ENGLISH} "Your library was kept in $DataPath. Installing again uses it."
LangString keptLibrary ${LANG_CZECH} "Knihovna zůstala ve složce $DataPath. Nová instalace ji použije."
