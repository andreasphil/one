import { newNavigationAction, useCommands } from "../lib/commands.js";
import { formatDate } from "../lib/format.js";
import { icon } from "../lib/icons.js";
import { getNotes } from "../state/notes.js";
import { getSaved } from "../state/saved.js";
import { getTags } from "../state/tags.js";

/** @import { Command } from "@andreasphil/command-bar" */
/** @import { NoteMeta } from "../lib/types.ts" */

export function init() {
  const { notes } = getNotes();
  const { saved } = getSaved();
  const { tags } = getTags();
  const { register } = useCommands();

  /** @param {NoteMeta} note */
  function formatNoteTitle(note) {
    let title = note.Title;
    if (note.IsChildNote && note.Date) title = `${title} (${formatDate(new Date(note.Date))})`;

    return title;
  }

  /** @type {Command[]} */
  const savedCommands = saved.map((i) => ({
    id: `saved:open:${i.URL}`,
    name: i.Title,
    groupName: "Saved",
    icon: icon("star"),
    action: newNavigationAction(i.URL),
  }));

  /** @type {Command[]} */
  const notesCommands = notes.map((i) => ({
    id: `note:open:${i.Slug}`,
    name: formatNoteTitle(i),
    groupName: "Notes",
    icon: icon("sticky-note"),
    action: newNavigationAction(`/notes/${i.Slug}/`),
  }));

  /** @type {Command[]} */
  const tagsCommands = tags.map((i) => ({
    id: `tag:open:${i}`,
    name: i,
    alias: [`#${i}`],
    groupName: "Tags",
    icon: icon("tag"),
    action: newNavigationAction(`/tags/${i}/`),
  }));

  /** @type {Command[]} */
  const commands = [
    // Navigation
    {
      id: "open:search",
      name: "Search",
      chord: "gs",
      groupName: "Open",
      icon: icon("search"),
      action: newNavigationAction("/search/"),
    },
    {
      id: "open:notes",
      name: "Notes",
      chord: "gn",
      groupName: "Open",
      icon: icon("sticky-note"),
      action: newNavigationAction("/notes/"),
    },
    {
      id: "open:tags",
      name: "Tags",
      chord: "gx",
      groupName: "Open",
      icon: icon("tag"),
      action: newNavigationAction("/tags/"),
    },
    {
      id: "open:today",
      name: "Today",
      chord: "gt",
      groupName: "Open",
      icon: icon("calendar"),
      action: newNavigationAction(`/notes/${new Date().toISOString().substring(0, 10)}/`),
    },

    // Utils
    {
      id: "reveal-in-sidebar",
      name: "Reveal in sidebar",
      groupName: "App",
      icon: icon("pipette"),
      action: () => {
        const current = document.querySelector('[aria-current="page"]');
        current?.scrollIntoView({ behavior: "smooth", block: "center" });
      },
    },
  ];

  register(...savedCommands, ...notesCommands, ...tagsCommands, ...commands);
}
