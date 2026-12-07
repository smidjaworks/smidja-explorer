// Find pictures with this face (board 147, Q4): from a face of the picture
// shown, find similar's tab opens on the pictures with a face like it, in
// the whole library first. Nothing is stored.

import * as api from "./api";
import type { FileFace, FileFaces } from "./faces";
import { complain } from "./problem";
import { openFace, openFaces } from "./tabs";

/** The folder a file is in; none when it cannot be read, which leaves the whole library as the scope. */
async function folderOf(file: number): Promise<api.SimilarFolder> {
  try {
    return await api.similarFolder(file);
  } catch {
    return { dir: 0, name: "" };
  }
}

/** Opens the pictures with a face like this one, in a new tab after the active one; a face the model has not read is not looked for. */
export async function findWith(row: api.FileRow, read: FileFaces, face: FileFace): Promise<void> {
  if (!face.read) return;
  const dir = await folderOf(row.id);
  openFace(
    { files: [row.id], name: row.name, dir: dir.dir, dirName: dir.name, rows: [row] },
    { face: face.number, box: face.box, width: read.width, height: read.height },
  );
}

/** The same from a face of the Faces view (board 151), which has been read. */
export async function findWithShown(face: api.ShownFace): Promise<void> {
  const dir = await folderOf(face.file.id);
  openFace(
    { files: [face.file.id], name: face.file.name, dir: dir.dir, dirName: dir.name, rows: [face.file] },
    { face: face.number, box: face.box, width: face.width, height: face.height },
  );
}

/** All faces (board 151): the Faces tab opens on the set the face is in. */
export async function allFacesOf(file: number, face: number): Promise<void> {
  try {
    openFaces(await api.faceSetOf({ file, face }));
  } catch (err) {
    complain(err);
  }
}
