// The Faces tab with no face looked for yet (board 172, G1): the empty
// state with Name a person…, which makes a person tag with Recognise by
// face on, as This is… does in the viewer, and Open the people in Tags.
// Only layout is written here.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import * as fv from "../faceview";
import { t } from "../i18n";
import { openTags } from "../tabs";
import * as tm from "../tagmanager";
import { Button, Checkbox, Field, Popover } from "../ui";
import { NsfwHidden } from "./NsfwHidden";
import { ToolState } from "./ToolTab";

/** Opens the tag manager on the person tags. */
function openPeople(): void {
  tm.show("person");
  openTags();
}

/** The empty tab: what starts the looking, Name a person… and Open the people in Tags, and the popover while naming. */
export function FacesStart(): JSX.Element {
  return (
    <div class="faces__start">
      <ToolState
        state="empty"
        icon="users"
        title={t("faceview.off")}
        action={t("faceview.namePerson")}
        onAction={() => (fv.naming.value = true)}
      >
        <NsfwHidden />
        {t("faceview.offBody")}
      </ToolState>
      <span>
        <Button size="sm" variant="plain" onClick={openPeople}>
          {t("faceview.openPeople")}
        </Button>
      </span>
      {fv.naming.value ? <NamePerson /> : null}
    </div>
  );
}

/** Name a person: the name, Recognise by face (on), and what to do next; Enter or Name makes the tag. */
function NamePerson(): JSX.Element {
  const [name, setName] = useState<string>("");
  const [byFace, setByFace] = useState<boolean>(true);
  const close = (): void => {
    fv.naming.value = false;
  };
  const make = (): void => void fv.namePerson(name, byFace);
  const footer = (
    <>
      <Button size="sm" onClick={close}>
        {t("faceview.namePerson.cancel")}
      </Button>
      <Button size="sm" variant="primary" disabled={name.trim() === ""} onClick={make}>
        {t("faceview.namePerson.make")}
      </Button>
    </>
  );
  return (
    <Popover
      title={t("faceview.namePerson.title")}
      onClose={close}
      closeLabel={t("faceview.namePerson.cancel")}
      autoFocus
      footer={footer}
    >
      <form
        class="faces__name"
        onSubmit={(e) => {
          e.preventDefault();
          make();
        }}
      >
        <Field label={t("faceview.namePerson.name")} value={name} onChange={setName} />
        <Checkbox label={t("tagman.face.switch")} checked={byFace} onChange={setByFace} />
        <p class="hint">{t("faceview.namePerson.then")}</p>
      </form>
    </Popover>
  );
}
