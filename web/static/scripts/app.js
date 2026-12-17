import { CopyButton } from "./components/copyButton.js";
import { RecentSearches } from "./components/recentSearches.js";
import { ShareButton } from "./components/shareButton.js";
import { StickyTitle } from "./components/stickyTitle.js";
import { init as initCopyCodeBlock } from "./features/copyCodeBlock.js";
import { init as initFocusKey } from "./features/focusKey.js";
import { init as initGlobalCommands } from "./features/globalCommands.js";
import { NoteView } from "./pages/note.js";
import { NotesView } from "./pages/notes.js";
import { SearchView } from "./pages/search.js";
import { TagsView } from "./pages/tags.js";

CopyButton.define();
RecentSearches.define();
ShareButton.define();
StickyTitle.define();

NoteView.define();
NotesView.define();
SearchView.define();
TagsView.define();

initCopyCodeBlock();
initFocusKey();
initGlobalCommands();
