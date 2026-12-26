# Changelog

## [1.9.0](https://github.com/agync/okf-wiki/compare/v1.8.0...v1.9.0) (2026-12-26)


### Features

* **agent:** add rules_for, trust-graded context_for and receipts ([6cbf0ae](https://github.com/agync/okf-wiki/commit/6cbf0aeecfeb9f0c8568f41d710b3e159b7c2fbd))
* **check:** add v0.3 validation, provenance health and code-drift ([8c05f80](https://github.com/agync/okf-wiki/commit/8c05f80e8e0a1799f4a20287af1660338819c73a))
* **diff:** add knowledge diff and Action PR delta ([9b5a22f](https://github.com/agync/okf-wiki/commit/9b5a22f7936eea38f4b7e1182f2c32ade7a9bc69))
* **digest:** add static digest surface and graph trust overlay ([5720839](https://github.com/agync/okf-wiki/commit/5720839bc47f6fbd00a882d79bc29149ff4f5b7c))


### Bug Fixes

* harden git-archive, drift globs, anchors, and offline digest ([19f2773](https://github.com/agync/okf-wiki/commit/19f277360846d336d8c015e5dee716c5f393257e))

## [1.8.0](https://github.com/agync/okf-wiki/compare/v1.7.0...v1.8.0) (2026-12-25)


### Features

* **agent:** add interfaces to pages.json, guidance to llms.txt, and --mcp-url ([4dc3c47](https://github.com/agync/okf-wiki/commit/4dc3c47e5712386f592b6f9037510b7a281eee7e))
* **mcp:** give result links a known host or none ([e762d98](https://github.com/agync/okf-wiki/commit/e762d98e0c7af640f0c91c5c5983bc84a9c5a70d))
* **render:** emit agent discovery links in HTML head and HTTP Link headers ([de5b270](https://github.com/agync/okf-wiki/commit/de5b270c2fac7beb1fe157f9755066b5949b125d))

## [1.7.0](https://github.com/agync/okf-wiki/compare/v1.6.0...v1.7.0) (2026-12-15)


### Features

* **site:** polish docs version pill and quick start ([84e91bb](https://github.com/agync/okf-wiki/commit/84e91bbf3094ab3cffa61577f6ec01866cbfa79f))


### Bug Fixes

* **render:** accept month-grouped log paths ([6b5c4ff](https://github.com/agync/okf-wiki/commit/6b5c4ff63b58f28becaf96b1b7f18ba92d36212d))
* **site:** give pipeline arrows room between cards ([55ea2ec](https://github.com/agync/okf-wiki/commit/55ea2ecc745f85516c2b18fa4a38e51aaebdf0a0))

## [1.6.0](https://github.com/agync/okf-wiki/compare/v1.5.0...v1.6.0) (2026-12-15)


### Features

* **render:** support OKF v0.3 bundles ([f99fcf3](https://github.com/agync/okf-wiki/commit/f99fcf3a4c482727a31618570c2104ed566e61aa))
* **site:** add landing page and Cloudflare build ([b6b41cb](https://github.com/agync/okf-wiki/commit/b6b41cb2655393e8a1e2b98dd75866f55a7d61d8))

## [1.5.0](https://github.com/agync/okf-wiki/compare/v1.4.1...v1.5.0) (2026-12-15)


### Features

* **render:** order pages with frontmatter ([f0008d7](https://github.com/agync/okf-wiki/commit/f0008d74e451398e1718df8f1bd8ea9b06658661))

## [1.4.1](https://github.com/agync/okf-wiki/compare/v1.4.0...v1.4.1) (2026-12-11)


### Bug Fixes

* **diagrams:** pin the CDN fallback to the vendored mermaid versions ([4701b87](https://github.com/agync/okf-wiki/commit/4701b877ad3bdd6bf2ce496a66c26dcd0894abaf))

## [1.4.0](https://github.com/agync/okf-wiki/compare/v1.3.0...v1.4.0) (2026-12-01)


### Features

* **gallery:** render an image gallery in markdown ([1e566c6](https://github.com/agync/okf-wiki/commit/1e566c6bc5dca5b3846905266d3b7ab272a969ed))

## [1.3.0](https://github.com/agync/okf-wiki/compare/v1.2.0...v1.3.0) (2026-11-21)


### Features

* **charts:** render vega-lite fences, load runtimes lazily ([9f75c89](https://github.com/agync/okf-wiki/commit/9f75c890ab663a921d4e6856306b7480543aab56))
* **connections:** drop empty panels on log entries, compact elsewhere ([ca97a71](https://github.com/agync/okf-wiki/commit/ca97a7177fa287776d2010b64821f33903d0c73d))
* **connections:** put each linked-from source on two lines ([ca4b6c2](https://github.com/agync/okf-wiki/commit/ca4b6c27d99096294c3822f07b2d37397b555dff))
* **diagrams:** open wide diagrams at a readable scale ([74286ad](https://github.com/agync/okf-wiki/commit/74286ada646dd519d522520d118977728758a21c))
* **graph:** fit the controls on one row, map first ([0da4851](https://github.com/agync/okf-wiki/commit/0da4851675150e37bd27d71ec02093a62a0a4bf1))
* **graph:** hide log entries and log-kind tags by default ([0e2f613](https://github.com/agync/okf-wiki/commit/0e2f61342b1487ec21e48ec19c6b0713cc7a842c))
* **graph:** map the wikis before their pages ([b7c6f01](https://github.com/agync/okf-wiki/commit/b7c6f0139ef6a22d09852e2b7da684016b708f2b))
* **graph:** scope by wiki and page type ([b3d84be](https://github.com/agync/okf-wiki/commit/b3d84be8242a6023828b7d6a6f5a6c2c81561281))
* **graph:** search tags and fit the map to phones ([17eef42](https://github.com/agync/okf-wiki/commit/17eef42f288ee6e31546aa14a0eb14dece8872c3))
* **log:** date log entries and walk them by time ([a2fda87](https://github.com/agync/okf-wiki/commit/a2fda8797e169f99b2004be17329eed342a975be))
* **search:** rank pages before the change log ([c37e9f3](https://github.com/agync/okf-wiki/commit/c37e9f3c94ab245b870a39aebe3c6848a761d8bc))
* **similar:** plan a capture before writing ([206e38c](https://github.com/agync/okf-wiki/commit/206e38c92d702878aaa8dc11e8c9c537f13efd28))
* **theme:** add a lead field that skips a repeated title ([df6a30d](https://github.com/agync/okf-wiki/commit/df6a30d7111958d6cc076dd099e674cbb6d36a23))
* **theme:** give the nav drawer a header with a close button ([6e79014](https://github.com/agync/okf-wiki/commit/6e79014fcc9d6411b1b392e745fa6515ee107e03))
* **theme:** label header icons with one tooltip style ([96d9005](https://github.com/agync/okf-wiki/commit/96d90058ac6e9643cc5b3337170e8f84a59c7295))
* **theme:** step long titles down one display size ([11629fc](https://github.com/agync/okf-wiki/commit/11629fc385bd20fbe3dedfd4bc2231dbe5eef247))


### Bug Fixes

* **graph:** keep names clear of section labels ([04cbaf6](https://github.com/agync/okf-wiki/commit/04cbaf6af1533a281c74c2fad72787c811b5b5e7))
* **graph:** keep names visible at full zoom ([f3b9b3d](https://github.com/agync/okf-wiki/commit/f3b9b3d04c1705e0b99fc2fe9045a99f9cfd19e7))
* **search:** drop keyboard hints on a touch device ([c978c29](https://github.com/agync/okf-wiki/commit/c978c29f7c7e0e21339a75403703a40725690257))
* **search:** leave diagram and chart source out of the index ([f8a63cd](https://github.com/agync/okf-wiki/commit/f8a63cdeb5f0081783777b70269f883d306192bf))
* **theme:** end a clipped breadcrumb in an ellipsis ([6d8dc75](https://github.com/agync/okf-wiki/commit/6d8dc754e651cd3472bb0a48c1d54a0e3f31a327))
* **theme:** keep three controls in the phone header ([282c4ad](https://github.com/agync/okf-wiki/commit/282c4ad9442e9d7c03871a2fb9fe4e913d60a4e6))
* **theme:** show a lone download as a text link ([8f00d27](https://github.com/agync/okf-wiki/commit/8f00d2767a0da231712dcae7532a428f63110de1))
* **toc:** render on this page only with two entries ([d5bb839](https://github.com/agync/okf-wiki/commit/d5bb8398af1cae083ba403aa9e4dd5029521b1ba))

## [1.2.0](https://github.com/agync/okf-wiki/compare/v1.1.0...v1.2.0) (2026-10-29)


### Features

* **wiki:** nest sidebar groups at every depth ([fdb3acd](https://github.com/agync/okf-wiki/commit/fdb3acd5aeca2d0d36ac393183ef22a9d4aeeb5d))


### Bug Fixes

* **release:** publish immutable releases in the documented order ([356a36c](https://github.com/agync/okf-wiki/commit/356a36c4094ddb6960dd97c5c59f2d4b9db1a81f))

## [1.1.0](https://github.com/agync/okf-wiki/compare/v1.0.0...v1.1.0) (2026-10-28)


### Features

* **graph:** draw a short label for long titles ([6c4bc5c](https://github.com/agync/okf-wiki/commit/6c4bc5c653e3ba25e440ff5515e285b186fd7d11))
* **graph:** report the node total once, grouped ([d57c45c](https://github.com/agync/okf-wiki/commit/d57c45c810789d9f5c66e5fc0665581e76d5c67c))
* **graph:** shorten a section name at a word ([e88b430](https://github.com/agync/okf-wiki/commit/e88b4306939757e26f00880e98ca1e200f1de322))
* **render:** warn on titles that cannot be names ([8988dfd](https://github.com/agync/okf-wiki/commit/8988dfddee32bb5e12901f074bf78130be127b55))

## 1.0.0 (2026-10-28)


### Features

* **action:** let the Action declare the pages' language ([b61af34](https://github.com/agync/okf-wiki/commit/b61af34c3dca4fcdbfe4e025019f0896bb65f01a))
* add --watch-interval for the reload poll ([f85143a](https://github.com/agync/okf-wiki/commit/f85143a2b39eec9709976dc60ad300537afa6239))
* **agent:** add changes and graph health ([ebeaf88](https://github.com/agync/okf-wiki/commit/ebeaf88ca8ce9a0332e2557d88eb4480f7c2d28e))
* **agent:** add graph neighbors and paths ([663f33c](https://github.com/agync/okf-wiki/commit/663f33c81fbfc989bb0314f6321239695ed2e7cc))
* **agent:** add llms.txt and pages.json ([22a6527](https://github.com/agync/okf-wiki/commit/22a6527cacaa825d9aa71a0f7e24fa535c926551))
* **agent:** add search and MCP search ([3533cf6](https://github.com/agync/okf-wiki/commit/3533cf61d5981430593d054d8acca034139b24d9))
* **agent:** publish the agent surface per wiki ([1002bea](https://github.com/agync/okf-wiki/commit/1002bea9b29330828ef7857c6f219f003a7a2163))
* **agent:** read pages and budgeted context ([a66c2da](https://github.com/agync/okf-wiki/commit/a66c2da24fcf19691eec4e0dbd03f550319e9bfb))
* bootstrap okf-wiki, a standalone OKF v0.2 wiki renderer and container ([c80a675](https://github.com/agync/okf-wiki/commit/c80a675c58ab35d099ce834118a8b8c09cf0e574))
* **bundle:** add opt-in source archive ([4d7b026](https://github.com/agync/okf-wiki/commit/4d7b026012f4eb8275073d1e2460fea20a924856))
* **code:** add a copy button to code and text blocks ([69bf223](https://github.com/agync/okf-wiki/commit/69bf223e44c8c9bfc0fcebb338182eea607f48a1))
* configurable header links ([f3024aa](https://github.com/agync/okf-wiki/commit/f3024aa750ce86f1c006d2dd65de8d152445bf39))
* configure the language the pages declare ([d5e92e2](https://github.com/agync/okf-wiki/commit/d5e92e2f45f21fd272a3e3c6e012c085262be625))
* diagram cards, natural width, error cards ([ae4db6e](https://github.com/agync/okf-wiki/commit/ae4db6e83708462d2542d105216d1bda81fe3500))
* **diagrams:** give the rendered SVG a name ([4882369](https://github.com/agync/okf-wiki/commit/488236951ad11071822f271b3d68a80701a75803))
* give a multi-site tree one brand and a root-down breadcrumb ([70036f1](https://github.com/agync/okf-wiki/commit/70036f10c49321c493465b317821c26810b0a8a6))
* **graph:** add an accessible list view ([c25fb4d](https://github.com/agync/okf-wiki/commit/c25fb4dd0750246940eda74eaf8aa383ee31d76a))
* **graph:** add cross-wiki edges ([15cef21](https://github.com/agync/okf-wiki/commit/15cef21c0947abc9a94c757442b975df93d297c9))
* **graph:** add local graphs and backlinks ([1e59318](https://github.com/agync/okf-wiki/commit/1e59318fac287c4100187fbe5e59d6a2f1c52bcd))
* **graph:** add typed page-order edges ([29cb9fb](https://github.com/agync/okf-wiki/commit/29cb9fb6ff65b5f826b6b4b4127b674e23aa3c67))
* **graph:** cluster sections and collapse tag hubs ([b106e5d](https://github.com/agync/okf-wiki/commit/b106e5d372f97d1f28ab1b709fd4cef8d53d03d6))
* **graph:** find paths between pages ([32e6189](https://github.com/agync/okf-wiki/commit/32e6189b7aa7edb6a20253dc2e6bd774cfa874b8))
* **graph:** group connections by source page ([6ab2469](https://github.com/agync/okf-wiki/commit/6ab24691b1f0e32618b078dab1a796b61188f696))
* **graph:** keep a dense graph readable ([b8994c6](https://github.com/agync/okf-wiki/commit/b8994c6d92a8f7bcbb65883b543654e141b7c94d))
* **graph:** make the force layout deterministic ([10bf3ce](https://github.com/agync/okf-wiki/commit/10bf3cec4e6b5d668a20c3e4a274e1b13512c4ff))
* **graph:** open search hits in the graph ([0f67721](https://github.com/agync/okf-wiki/commit/0f67721975fe20da02e5e82abf8609004f090ca9))
* **graph:** serve the graph catalogue as a browser view ([5996d0b](https://github.com/agync/okf-wiki/commit/5996d0ba2b96f322482d86916a33d63c57452d74))
* **graph:** share graph view state ([1dbe141](https://github.com/agync/okf-wiki/commit/1dbe1416d8c97cd5b92c758afd7f409da5b152be))
* **graph:** tier labels by zoom ([d4fa214](https://github.com/agync/okf-wiki/commit/d4fa214743f2627dcd6cda9533375811bf46fc03))
* **graph:** write a structural graph catalogue ([09e08db](https://github.com/agync/okf-wiki/commit/09e08dbca8799d617af283dbcf88d57b6a43ba9b))
* group a multi-site index into wikis and folders ([41fd163](https://github.com/agync/okf-wiki/commit/41fd163ed4c36409a363acb58b34a1af133fc245))
* heading anchors, H2-only contents ([ee72dbe](https://github.com/agync/okf-wiki/commit/ee72dbe5988f8060b4cc9630de729c1841d31cae))
* **lightbox:** open content images in the pan/zoom viewer ([d72dc0f](https://github.com/agync/okf-wiki/commit/d72dc0fad564cc5070068c774883fe44517b903c))
* make a multi-site group card fully clickable ([899e0d8](https://github.com/agync/okf-wiki/commit/899e0d878e1fabe2afa76e02d0e4005029f44daf))
* **mcp:** federate published wikis ([870bd77](https://github.com/agync/okf-wiki/commit/870bd7752c5da6664cda3be9ae24f291b65d4790))
* nest a sub-directory of a section in the sidebar ([f78d10f](https://github.com/agync/okf-wiki/commit/f78d10fcbf93e9ca0624e74127f64e69e91d55f4))
* numbered source citations ([f57423a](https://github.com/agync/okf-wiki/commit/f57423ab9b9028ed413a63248a3f7f1e10f8c357))
* print cleanly and download the Markdown ([3fbd315](https://github.com/agync/okf-wiki/commit/3fbd315efe49cec7033c728c48a40ab1ca3baaa9))
* read a sidebar group's pages as its leaves ([c160455](https://github.com/agync/okf-wiki/commit/c1604558393d130c28154dd1f805c4141541523b))
* **release:** add release-please and semver tag checks ([59169d8](https://github.com/agync/okf-wiki/commit/59169d8e30798d1c678e722342a03c575f36e67d))
* **release:** publish static binary archives ([b325706](https://github.com/agync/okf-wiki/commit/b32570602c157de6ae02dce7f42ab852473dcf7c))
* render a content tree as a set of wikis ([eb20d50](https://github.com/agync/okf-wiki/commit/eb20d50b30adf5526232a327d660a5ecb1d0cc01))
* **render:** add a portable offline mode ([fef19bf](https://github.com/agync/okf-wiki/commit/fef19bf7d9b19db7a913e7844288be4fddf796e6))
* search a multi-site tree from one index ([ea61b5b](https://github.com/agync/okf-wiki/commit/ea61b5b78e919a64bae7ba71915189da4fb06926))
* **search:** rank whole-word and repeated matches higher ([38e4ae1](https://github.com/agync/okf-wiki/commit/38e4ae173bbb0b8293407bf2bc9f9981073eabda))
* **serve:** make the MCP path prefix optional ([149dc61](https://github.com/agync/okf-wiki/commit/149dc61326c2a9146862ba62bb7b6515672bcd03))
* **serve:** mount the MCP endpoint on the wiki listener ([28893a4](https://github.com/agync/okf-wiki/commit/28893a44a1a821e9845965335c2b8fe4d6919f36))
* show an optional version tag ([5eaf365](https://github.com/agync/okf-wiki/commit/5eaf365d99128783017bf0a1a13ed4caa1d08144))
* tag pages, linked chips, and #tag search ([e5317dd](https://github.com/agync/okf-wiki/commit/e5317ddad2fa8aedd75f84af691d2552537c6dd1))
* **theme:** add a full-width reading mode ([bccee95](https://github.com/agync/okf-wiki/commit/bccee950f4a739e67c0309bc103d2babd4f72632))
* three-column layout with prev/next cards ([cf09bc8](https://github.com/agync/okf-wiki/commit/cf09bc8dfe3a10dba672a8fb83110034d0f9e09c))
* watch the bundle and re-render while serving ([4137c4e](https://github.com/agync/okf-wiki/commit/4137c4ed700ae25895c6c818fb98e7b14b96d15b))


### Bug Fixes

* 44px touch targets for buttons on mobile ([d4ab056](https://github.com/agync/okf-wiki/commit/d4ab056bacd80eea20727c85f43c3d6e4c37db8a))
* a failed diagram keeps its source text ([a402075](https://github.com/agync/okf-wiki/commit/a402075d5d9625fa58cb66e598c0114bc6c73233))
* a theme that cannot execute fails the render ([70c7968](https://github.com/agync/okf-wiki/commit/70c79681f00066dfde27b77534eb41f5c5081147))
* **agent:** correct previous and next direction ([2e08451](https://github.com/agync/okf-wiki/commit/2e084518e06cbf458ca4f8269001603cf90d48d1))
* **agent:** flag index-capped sections ([dac3ea0](https://github.com/agync/okf-wiki/commit/dac3ea056523180f58a0c75fdd30ee350eb7ca14))
* **agent:** harden manifest links and tests ([cf6e5d7](https://github.com/agync/okf-wiki/commit/cf6e5d733239ec5c0def67ab1eaf4e71a9a46ac4))
* anchor the prev/next cards on a short page ([e96324c](https://github.com/agync/okf-wiki/commit/e96324cb0fcdd2d2d320203f44cf951cadb18e3b))
* announce position, stop shouting labels ([fe4cab0](https://github.com/agync/okf-wiki/commit/fe4cab03f3039df1f14fae724906af701e988ff8))
* ask the flag set which flags take no value ([12bf79b](https://github.com/agync/okf-wiki/commit/12bf79b1cbfdcce79635a9b3c402eac2ddb7207f))
* build a render beside the output and swap it in ([185d264](https://github.com/agync/okf-wiki/commit/185d264a2ca7772bebf63c16d3af05bb8c01ea33))
* bundle assets are copied and images resolve ([e09c02f](https://github.com/agync/okf-wiki/commit/e09c02f523a2f34051b1d047f243cbe961ce3424))
* callouts are notes and headers carry scope ([df54e16](https://github.com/agync/okf-wiki/commit/df54e16ac89144a4b44858c15f1db61fcb073e72))
* copy a linked bundle's assets, not just its pages ([ba2b6f9](https://github.com/agync/okf-wiki/commit/ba2b6f9f7dd6aee23debeba4ac3aaac42df9a69e))
* deploy Pages after the image publishes ([f740a2a](https://github.com/agync/okf-wiki/commit/f740a2ad09473780bf172ee8211d31e3a85955aa))
* diagrams follow the page ground in light mode ([c21c4fe](https://github.com/agync/okf-wiki/commit/c21c4fe4d8620af88995656ed3305f2d6b2e3f28))
* drain in-flight requests on shutdown ([f0c30ed](https://github.com/agync/okf-wiki/commit/f0c30ed777de194f3735d9470a0459930fb6d80a))
* drop the permalink from the diagram title ([e22fe7c](https://github.com/agync/okf-wiki/commit/e22fe7c8a9ca8b0c6b5d77821d836adb03df9df7))
* fit a site card's description in three lines ([443b201](https://github.com/agync/okf-wiki/commit/443b2016476d3929cdf1bc401dc05b13b756265f))
* follow directory symlinks under --multi-site ([2ccae9c](https://github.com/agync/okf-wiki/commit/2ccae9c6acd16c51a1075b7c77c47e57c461dbc6))
* give a tree tag page the trail of its wiki ([6095bf3](https://github.com/agync/okf-wiki/commit/6095bf3678d556ac775dac3572daec3e94c525cc))
* **graph:** keep path edges and labels visible ([342db38](https://github.com/agync/okf-wiki/commit/342db388c758afdd2b723bbacd26783b7d94c4df))
* **graph:** keep search matches lit in focus ([543bec2](https://github.com/agync/okf-wiki/commit/543bec2f3e51e49560ca4dcccf08b5b7cd8b966f))
* **graph:** restore the node tab stop after an empty filter ([d944780](https://github.com/agync/okf-wiki/commit/d944780f72b1892b2e67fefd40802783ed65cbbd))
* heading ids are unique within a page ([045a396](https://github.com/agync/okf-wiki/commit/045a396edc31d18ea42dfc5c748ceaf6c566d8a4))
* keep a root wiki's index and fit the search footer ([22fee77](https://github.com/agync/okf-wiki/commit/22fee77bd67945cf4d1f6b1ec45edcc9c8cfc8c0))
* keep in-wiki nav links out of Elsewhere ([f17c77b](https://github.com/agync/okf-wiki/commit/f17c77be53d2da8041ff083fc638694731a63db2))
* keep the search modal inside a phone viewport ([60673e7](https://github.com/agync/okf-wiki/commit/60673e7f725f286b6f90621823f3314863942f28))
* let a group index's cards size to content in one column ([e7f36bb](https://github.com/agync/okf-wiki/commit/e7f36bb02c9a74e9506e13a8ccc7d7ee3140e7c8))
* line up the wiki cards of a multi-site group index ([f0fe12b](https://github.com/agync/okf-wiki/commit/f0fe12b534cdde7f6c431e69dcb54cfa948e66e5))
* link the theme stylesheets instead of importing them ([9e4a55d](https://github.com/agync/okf-wiki/commit/9e4a55d526a3f54209263006fe47885bf293ee54))
* mark the last section at the end of a page ([5f31ae0](https://github.com/agync/okf-wiki/commit/5f31ae0fe3539df10792e0a48ecbeaac5f7e3fb5))
* match an alert marker without regard to case ([2a470a6](https://github.com/agync/okf-wiki/commit/2a470a6b192e089d71404090ae96d21fcb97b9b5))
* **mcp:** harden federated sources ([ee242f5](https://github.com/agync/okf-wiki/commit/ee242f5bca44525320a07bd5c19a185798ba5872))
* **mcp:** persist render base in search index ([9f3c8b4](https://github.com/agync/okf-wiki/commit/9f3c8b439cf7837d88ecf71be771e2ea69694d27))
* nested content directories are rendered ([7fe767b](https://github.com/agync/okf-wiki/commit/7fe767b4853e4c1f58392f081e3318da57d43dcd))
* one search button, icon-only menu on mobile ([37cde7b](https://github.com/agync/okf-wiki/commit/37cde7bffb2bbf739b4cc7c3685c24abdc28ed49))
* open diagrams fitted and let the card zoom ([f02c0c4](https://github.com/agync/okf-wiki/commit/f02c0c4ad56b6ec699612dccb174078b66b59218))
* page chips name tags with a hash ([4f7640f](https://github.com/agync/okf-wiki/commit/4f7640f7f65aa7f0733a226e197aa09395f26987))
* preload the wordmark so it does not paint late ([40147bb](https://github.com/agync/okf-wiki/commit/40147bbb68a5586fbaff1a521e57370305bdc0a4))
* put the diagram toolbar above the drawing ([b0fda2d](https://github.com/agync/okf-wiki/commit/b0fda2d02caffe191f11d3fac6da94a59d914a41))
* render diagrams at natural width in the card ([0aa0982](https://github.com/agync/okf-wiki/commit/0aa0982ea2efa3ee32ebe79bb0a98aeb5e8bb7ac))
* require the diagram runtime when needed ([41ffa6f](https://github.com/agync/okf-wiki/commit/41ffa6fd0b7946d3111ad3a3bfc7e1559de086be))
* resolve bundle-relative links from the root ([98a76b3](https://github.com/agync/okf-wiki/commit/98a76b332b1808ca8c0416615be2bf3c12dec91a))
* restore the mobile page padding ([748a055](https://github.com/agync/okf-wiki/commit/748a0552aa6466a8c2f18fe9eec09d8c3a85872a))
* **search:** name, trap and announce the dialog ([15c4db9](https://github.com/agync/okf-wiki/commit/15c4db9edf182719ddcee090feba36f95e0f77c7))
* section titles capitalise by character ([6cfc4f7](https://github.com/agync/okf-wiki/commit/6cfc4f7e45e3677d9766c32cf91694df49cf2288))
* send an ETag so a re-render revalidates to a 304 ([784a349](https://github.com/agync/okf-wiki/commit/784a349b5a47f41d847a5adde777e1bf1b2529bf))
* serve an index.html request without a redirect ([5285ddb](https://github.com/agync/okf-wiki/commit/5285ddb1b40c5a43f532264f1b504461e819ecc4))
* serve binds loopback by default ([a7a90de](https://github.com/agync/okf-wiki/commit/a7a90dec104c2b7d2261700798f4ac4615264c8d))
* serve no longer panics at the root base ([099b86f](https://github.com/agync/okf-wiki/commit/099b86f77eb241fb058a5aecf03cc9aab1daf3e1))
* **sidebar:** align group heading with siblings ([bf3f5fe](https://github.com/agync/okf-wiki/commit/bf3f5fe0fbce2ff94052caf8025b5d50463d5003))
* skip a wiki that cannot be read instead of failing the tree ([455490e](https://github.com/agync/okf-wiki/commit/455490eea3799e559dae077f2588adcf5d018c24))
* state names are visible in state diagrams ([c5388ce](https://github.com/agync/okf-wiki/commit/c5388ce36e837f67ca81345b7d6663c394f542fe))
* stop an inline node from opening a callout ([ab89b87](https://github.com/agync/okf-wiki/commit/ab89b87f4ab614b13aed6012c8491c3d76229672))
* stop search hanging before the index loads ([f4cc0e8](https://github.com/agync/okf-wiki/commit/f4cc0e82ce04237dc82946836d57d3ab55293e6e))
* stop the dark page flashing white between pages ([c579f98](https://github.com/agync/okf-wiki/commit/c579f984deaa5e45cd1aec3cb5ba9166b943055e))
* the positional output directory is honoured ([40011e6](https://github.com/agync/okf-wiki/commit/40011e66ed19257350c3497eacd2ccbe835ecfdd))
* **theme:** give subheadings the heading permalink ([5afdc0d](https://github.com/agync/okf-wiki/commit/5afdc0d44b73eab080545160b2b186d9af76a8f5))
* tidy the contents dropdown and marker ([427f199](https://github.com/agync/okf-wiki/commit/427f199fcdd9c4cf9d0955fc5a13b54891beb51c))
* write group-index assets under the tree base ([7348239](https://github.com/agync/okf-wiki/commit/734823904bb8ec588e116f7dd6f2c2b0b1f383a3))


### Performance Improvements

* **search:** load page text in the background ([af7b016](https://github.com/agync/okf-wiki/commit/af7b01687e72e5825ddce913b1830a748ebeaa5f))
* **search:** lowercase entries once and debounce input ([1558b38](https://github.com/agync/okf-wiki/commit/1558b38b82bdb637abb16e77a1efe52f94f2e2ba))
* **search:** store page metadata once in the index ([98e92e2](https://github.com/agync/okf-wiki/commit/98e92e29bbf59318b48ec0235694bb63a95ab382))
* **serve:** gzip compressible responses ([ced1d48](https://github.com/agync/okf-wiki/commit/ced1d481ad66876eb080bd06626d998e81709c7c))
