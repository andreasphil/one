import { CopyButton } from "./components/copyButton.js";
import { RecentSearches } from "./components/recentSearches.js";
import { ShareButton } from "./components/shareButton.js";
import { Toc } from "./components/toc.js";
import { init as initCopyCodeBlock } from "./features/copyCodeBlock.js";
import { init as initFocusKey } from "./features/focusKey.js";
import { init as initGlobalCommands } from "./features/globalCommands.js";
import { init as initLightbox } from "./features/lightbox.js";
import { NoteView } from "./views/note.js";
import { NotesView } from "./views/notes.js";
import { SearchView } from "./views/search.js";
import { TagsView } from "./views/tags.js";

CopyButton.define();
RecentSearches.define();
ShareButton.define();
Toc.define();

NoteView.define();
NotesView.define();
SearchView.define();
TagsView.define();

initCopyCodeBlock();
initFocusKey();
initGlobalCommands();
initLightbox();
