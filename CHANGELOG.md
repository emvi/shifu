# Changelog

## 1.9.2

* added safe URL template function "url"

## 1.9.1

* added missing AGENTS.md to the init command
* updated dependencies

## 1.9.0

* added database collections
* added database collections to the admin UI
* added template functions `dbFind`, `dbFindOne`, `dbGet`, `dbCount`, and `dbPage` to read collections
* fixed server shutdown issue

## 1.8.0

* added resizing to media window
* added alternative file view and selection in media window
* sync references on startup and pull
* delete reference from database on startup, pull, and on deletion
* fixed caching media files after overwriting an existing file

## 1.7.3

* added HTML editor button
* updated dependencies

## 1.7.2

* allow all users to edit references
* allow extracting zip files on upload
* existing files are not rejected if the overwrite option isn't set
* updated dependencies

## 1.7.1

* fixed generating llms.txt on large sites

## 1.7.0

* added support for llms.txt
* added support for generating Markdown version of pages with a static path
* updated AGENTS.md
* updated dependencies

## 1.6.0

* added server project initialization command
* improved regular project initialization
* updated AGENTS.md
* updated dependencies

## 1.5.1

* fixed editing nested references
* fixed editing nested elements if they are not part of a reference

## 1.5.0

* improved admin UI design
* referenced elements can now be directly edited from the page tree
* referenced elements now show fields to overwrite copy and variables
* referenced element children can now be edited from the page tree
* references can now be edited from the references window without using JSON
* added AGENTS.md
* updated dependencies

## 1.4.0

* added copying pages
* added dereferencing elements
* fixed saving pages
* increased icon and button sizes
* updated dependencies

## 1.3.2

* added color field type
* increased font size of admin UI
* updated dependencies

## 1.3.1

* applied go fix command
* updated dependencies

## 1.3.0

* added limiting window positions to screen space
* added stop dragging if the cursor leaves the screen space or on mouse button up
* added sorting languages when editing an element
* added renaming elements
* added directory selection to pages and media when creating child directories
* added moving media files and pages
* improved design
* fixed media selection affecting media window
* updated dependencies

## 1.2.2

* added idle timeout configuration
* fixed missing error message translations
* updated dependencies

## 1.2.1

* fixed showing UI when cache is enabled
* upgraded to Go version 1.25
* updated dependencies

## 1.2.0

* added `Content.Clone()` method
* added file name sanitization
* changed `adminHead` and `loggedIn` parameters to use the page instead of the request directly
* fixed checking if user is logged in for the admin UI
* fixed data select fields when the key is different from the value
* fixed tree state not being applied to individual pages
* fixed editing media file names
* fixed URL encoding paths for file synchronization
* updated dependencies

## 1.1.2

* improved synchronization mutexes
* fixed constructor name
* fixed copying content fields

## 1.1.1

* fixed empty filter list filtering all references
* updated dependencies

## 1.1.0

* added template filter for child elements
* improved docs
* fixed page label styling
* fixed creating a new page when another one was already selected
* updated dependencies

## 1.0.2

* added distance between icons and label in tree view
* added opening route icon shortcut to page dialog
* updated page management to use the inline form instead of a dialog for new pages
* fixed text editor buttons

## 1.0.1

* fixed z-index for windows

## 1.0.0

* added admin UI
* added default page and markup when no content is present 
* always use file system provider if dev mode is enabled
* updated dependencies

## 0.13.0

* removed dir parameter from `Server.Start`

## 0.12.0

* added local and remote file synchronization
* improved configuration format
* added secrets configuration
* removed auto-updates for configuration (wasn't really useful)
* updated dependencies

## 0.11.2

* added args to custom handler

## 0.11.1

* fixed unused parameter

## 0.11.0

* allow matching routes
* allow overwriting default 404-page routes
* added an error message when folders do not match expected project structure
* added support for translated 404 error pages
* updated dependencies

## 0.10.1

* updated dependencies

## 0.10.0

* fixed concurrent data access
* updated Go version
* updated dependencies

## 0.9.2

* changed page log time from ns to ms

## 0.9.1

* fixed blocking analytics requests

## 0.9.0

* fixed configuration in readme
* upgraded to Go version 1.23
* updated dependencies

## 0.8.2

* fixed custom handler lock

## 0.8.1

* fixed creating Pirsch analytics client when client secret is not configured
* updated dependencies

## 0.8.0

* added page cache
* added log level configuration
* added logging page render time in debug mode
* updated dependencies

## 0.7.5

* fixed deadlock when updating content in dev mode
* fixed waiting for analytics provider when sending page views
* updated Go version
* updated dependencies

## 0.7.4

* fixed loading refs before page content and experiments
* fixed deadlock
* updated Go version
* updated dependencies

## 0.7.3

* fixed hostname in canonical link

## 0.7.2

* fixed server setup

## 0.7.1

* fixed sitemap setup

## 0.7.0

* exposed server sitemap

## 0.6.2

* fixed router setup

## 0.6.1

* fixed router setup

## 0.6.0

* added optional router to server options

## 0.5.0

* exported new server struct
* exposed server router and content
* fixed concurrency issue

## 0.4.0

* fixed concurrency issue

## 0.3.0

* fixed loading templates if dev is set to false
* increased fs provider reload timer

## 0.2.0

* fixed lower case paths

## 0.1.0

Initial release.
