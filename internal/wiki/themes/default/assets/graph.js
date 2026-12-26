(function () {
  'use strict';

  var app = document.getElementById('graphApp');
  if (!app) return;

  var NS = 'http://www.w3.org/2000/svg';
  var W = 1000;
  var H = 700;
  // Below this text size an edge is a grey wash rather than a structure.
  var EDGE_MIN_TEXT_PX = 4;
  var LABEL_LIMIT = 50;
  var LOCAL_VIEW_NODES = 250;
  // A first page keeps the HTML list responsive and its one roving tab stop
  // useful on a large catalogue. Show all is an explicit choice.
  var LIST_NODE_LIMIT = 200;
  var LIST_EDGE_LIMIT = 300;
  // The graph is a structural view, not an archive viewer. A large tree opens
  // with its log entries out of the way; the Type control brings them back.
  var LOG_TYPE = 'Log Entry';
  var TYPE_ALL = 'all';
  var TYPE_CONTENT = 'content';
  var TAG_HUB_LIMIT = 500;
  // Screen pixels per world unit for the first view and for a focused
  // neighbourhood. Names are drawn at 11 screen pixels, so these set how much
  // of the graph fits on screen at a readable size.
  var READABLE_SCALE = 0.9;
  var FOCUS_SCALE = 0.45;
  // Above this scale the individual edges are worth drawing; at the overview
  // the section cells carry the structure instead.
  var CELL_EDGE_SCALE = 1.0;
  // Below this screen scale a plain page keeps its name back and only hubs
  // label the map. Zooming in brings the page names in.
  var PAGE_LABEL_SCALE = 0.9;

  var svg = document.getElementById('graphSvg');
  var sectionLayer = document.getElementById('graphSectionLayer');
  var edgeLayer = document.getElementById('graphEdges');
  var nodeLayer = document.getElementById('graphNodes');
  var status = document.getElementById('graphStatus');
  var logToggle = document.querySelector('.graph-log-toggle');
  var filter = document.getElementById('graphFilter');
  var kind = document.getElementById('graphKind');
  var siteField = document.getElementById('graphSiteField');
  var siteSelect = document.getElementById('graphSite');
  var typeField = document.getElementById('graphTypeField');
  var typeSelect = document.getElementById('graphType');
  var kindField = document.getElementById('graphKindField');
  var sectionsField = document.getElementById('graphSectionsField');
  var tagHubsField = document.getElementById('graphTagHubsField');
  var labelsField = document.getElementById('graphLabelsField');
  var displayMenu = document.getElementById('graphDisplay');
  var filtersBtn = document.getElementById('graphFiltersBtn');
  var filtersPanel = document.getElementById('graphFilters');
  var pathBox = document.getElementById('graphPath');
  var sectionsCheck = document.getElementById('graphSections');
  var tagHubsCheck = document.getElementById('graphTagHubs');
  var labels = document.getElementById('graphLabels');
  var trustCheck = document.getElementById('graphTrust');
  var trustLegend = document.getElementById('graphTrustLegend');
  var pathFrom = document.getElementById('graphPathFrom');
  var pathTo = document.getElementById('graphPathTo');
  var pathFind = document.getElementById('graphPathFind');
  var pathClear = document.getElementById('graphPathClear');
  var pathStatus = document.getElementById('graphPathStatus');
  var tagsDetails = document.getElementById('graphTags');
  var tagsSummary = document.getElementById('graphTagsSummary');
  var tagsMenu = document.getElementById('graphTagsMenu');
  var tagsList = null;
  var tagSearch = null;
  var tagSingles = null;
  var listStatus = document.getElementById('graphListStatus');
  var listNodes = document.getElementById('graphListNodes');
  var listEdges = document.getElementById('graphListEdges');
  var listNodesTitle = document.getElementById('graphListNodesTitle');
  var listEdgesTitle = document.getElementById('graphListEdgesTitle');
  var fit = document.getElementById('graphFit');
  var clearFocusLink = document.getElementById('graphClearFocus');
  var download = document.getElementById('graphDownload');
  var details = document.getElementById('graphDetails');

  var base = app.getAttribute('data-graph-base') || '/';
  if (base.charAt(base.length - 1) !== '/') base += '/';

  var state = {
    allNodes: [],
    allEdges: [],
    scopeNodes: [],
    nodes: [],
    edges: [],
    edgeElements: [],
    raw: '',
    selected: null,
    tabbable: null,
    adj: Object.create(null),
    focus: null,
    focusCount: 0,
    focusHops: 0,
    pendingFocus: null,
    focusMissing: false,
    site: '',
    siteTitle: '',
    siteMissing: false,
    siteByKey: Object.create(null),
    sitePages: Object.create(null),
    siteMap: false,
    mapGroups: Object.create(null),
    mapActive: false,
    labelsPrev: true,
    hasTypeControl: false,
    cellEdgeCount: 0,
    typeFilter: TYPE_ALL,
    defaultType: TYPE_ALL,
    typeBySlug: Object.create(null),
    typeMissing: false,
    hasLogs: false,
    isTree: null,
    logHidden: 0,
    selectedTags: [],
    tagBySlug: Object.create(null),
    nodeByID: Object.create(null),
    showTagHubs: true,
    clusterSections: true,
    sectionCells: null,
    clusterLabels: Object.create(null),
    legacySections: false,
    layoutGeneration: 0,
    layoutNudges: 0,
    listAllNodes: false,
    listAllEdges: false,
    anchor: null,
    hubIDs: Object.create(null),
    path: null,
    overview: false,
    query: '',
    labelScale: 0,
    cullView: null,
    dragMoved: false,
    dragFrom: null,
    scale: 1,
    labelFrame: 0,
    widths: Object.create(null),
    view: { x: 0, y: 0, w: W, h: H },
    step: 0,
    totalTicks: 0,
    dragging: null,
    panning: null
  };

  // The force layout's only random choice is the tiny nudge when two nodes
  // land on the same point. A content seed makes that choice repeatable
  // without changing the layout's shape.
  var layoutRandom = seededRandom(1);

  // A node press captures the pointer, so the click that follows can land on
  // the svg rather than the node. The background click would then clear the
  // panel the press just opened; swallow that one click instead.
  var swallowClick = false;

  download.disabled = true;

  function setStatus(text, isError) {
    status.textContent = text;
    status.classList.toggle('is-error', !!isError);
    if (logToggle) logToggle.hidden = true;
  }

  // The pill beside the status line that brings the hidden log entries back,
  // or hides them again once they are shown. It drives the Type control, so
  // the URL and history follow it the same way.
  function syncLogToggle() {
    if (!logToggle || !typeSelect || !state.hasTypeControl || state.siteMap) return;
    if (state.logHidden) {
      logToggle.textContent = 'Show ' + formatCount(state.logHidden) + ' log entries';
      logToggle.setAttribute('data-type', TYPE_ALL);
      logToggle.hidden = false;
      return;
    }
    var logsInScope = state.typeFilter === TYPE_ALL && state.allNodes.some(function (n) {
      return n.kind === 'page' && !n.stub && siteMatches(n) && n.type === LOG_TYPE;
    });
    if (!logsInScope) return;
    logToggle.textContent = 'Hide log entries';
    logToggle.setAttribute('data-type', TYPE_CONTENT);
    logToggle.hidden = false;
  }

  function nodeRadius(n) {
    if (n.kind === 'site') return Math.min(46, 8 + Math.sqrt(n.pages || 0) * 1.2);
    return 5 + Math.min(10, Math.sqrt(n.degree) * 2.2) + (n.kind === 'tag' ? 1 : 0);
  }

  function labelText(title) {
    return title.length > 32 ? title.slice(0, 31).replace(/\s+$/, '') + '\u2026' : title;
  }

  function ariaLabel(n) {
    if (n.kind === 'site') {
      return 'Open ' + n.short + ', wiki, ' + countText(n.pages || 0, 'page', 'pages') +
        ', ' + countText(n.tagCount || 0, 'tag', 'tags');
    }
    var what = n.kind === 'tag' ? 'tag' : n.stub ? 'missing page' : 'page';
    var links = 0;
    (state.adj[n.id] || []).forEach(function (link) {
      if (link.kind === 'link' || link.kind === 'path') links += 1;
    });
    var bits = [n.short, what];
    if (n.type) bits.push(n.type);
    if (n.site) bits.push(n.site);
    bits.push(countText(links, 'link', 'links'));
    return bits.join(', ');
  }

  function countText(count, one, many) {
    return count + ' ' + (count === 1 ? one : many);
  }

  // A catalogue can hold thousands of nodes, and a grouped number reads at a
  // glance where five digits run together.
  function formatCount(count) {
    return String(count).replace(/\B(?=(\d{3})+(?!\d))/g, ',');
  }

  // The graph builder slugifies tags with the same alphabet as page slugs: a
  // lower-case word, with spaces, hyphens and underscores folded to hyphens.
  // The URL carries the slug so a tag with two spellings still has one filter.
  function tagSlug(value) {
    return String(value).toLowerCase()
      .replace(/[ _]/g, '-')
      .replace(/[^a-z0-9-]/g, '')
      .replace(/-+/g, '-')
      .replace(/^-|-$/g, '');
  }

  function uniqueTagSlugs(values) {
    var out = [];
    values.forEach(function (value) {
      var slug = tagSlug(value);
      if (slug && out.indexOf(slug) === -1) out.push(slug);
    });
    return out;
  }

  function tagSlugOfNode(n) {
    if (!n || n.kind !== 'tag') return '';
    var at = n.id.lastIndexOf('tag:');
    return at === -1 ? '' : n.id.slice(at + 4);
  }

  function tagLabel(slug) {
    var tag = state.tagBySlug[slug];
    return tag ? tag.title : '#' + slug;
  }

  function typeSlug(value) {
    var slug = tagSlug(value);
    return slug || 'untyped';
  }

  function siteKeyOf(n) {
    return n && n.siteKey ? n.siteKey : '';
  }

  function siteTitleOf(n) {
    return n && n.site ? n.site : siteKeyOf(n);
  }

  function isTreeCatalogue() {
    if (state.isTree !== null) return state.isTree;
    state.isTree = state.allNodes.some(function (n) { return !!n.siteKey; });
    return state.isTree;
  }

  function groupLabel(key) {
    return key.replace(/[-_]/g, ' ').replace(/\b\w/g, function (c) {
      return c.toUpperCase();
    });
  }

  // siteOptionLabel names a wiki in the tree. The title alone repeats between
  // groups ("Operations"), so a nested wiki carries its parent directory.
  function siteOptionLabel(site) {
    var at = site.key.lastIndexOf('/');
    var parent = at === -1 ? '' : site.key.slice(0, at).split('/').pop();
    var label = site.title + (parent ? ' (' + groupLabel(parent) + ')' : '');
    return label + ' \u00b7 ' + formatCount(site.pages) + (site.pages === 1 ? ' page' : ' pages');
  }

  function initSiteControl() {
    var byKey = Object.create(null);
    state.allNodes.forEach(function (n) {
      var key = siteKeyOf(n);
      if (!key) return;
      if (!byKey[key]) byKey[key] = { key: key, title: siteTitleOf(n), pages: 0 };
      if (n.kind === 'page' && !n.stub) byKey[key].pages += 1;
    });
    state.siteByKey = byKey;
    state.sitePages = Object.create(null);
    Object.keys(byKey).forEach(function (key) {
      state.sitePages[key] = byKey[key].pages;
    });
    var sites = Object.keys(byKey).map(function (key) {
      return byKey[key];
    }).sort(function (a, b) {
      return a.title.localeCompare(b.title) || a.key.localeCompare(b.key);
    });
    if (!sites.length || !siteSelect || !siteField) return;
    siteField.hidden = false;
    siteSelect.textContent = '';
    var all = document.createElement('option');
    all.value = '';
    all.textContent = 'All wikis (' + sites.length + ')';
    siteSelect.appendChild(all);

    var groups = Object.create(null);
    sites.forEach(function (site) {
      var at = site.key.indexOf('/');
      var key = at === -1 ? '' : site.key.slice(0, at);
      (groups[key] || (groups[key] = [])).push(site);
    });
    Object.keys(groups).sort().forEach(function (key) {
      var group = document.createElement('optgroup');
      group.label = key ? groupLabel(key) : 'Top level';
      groups[key].forEach(function (site) {
        var option = document.createElement('option');
        option.value = site.key;
        option.textContent = siteOptionLabel(site);
        group.appendChild(option);
      });
      siteSelect.appendChild(group);
    });
  }

  function initTypeControl() {
    var counts = Object.create(null);
    state.allNodes.forEach(function (n) {
      if (n.kind !== 'page' || n.stub) return;
      var type = n.type || 'Untyped';
      counts[type] = (counts[type] || 0) + 1;
    });
    var types = Object.keys(counts).sort(function (a, b) {
      return counts[b] - counts[a] || a.localeCompare(b);
    });
    state.typeBySlug = Object.create(null);
    types.forEach(function (type) {
      var slug = typeSlug(type);
      if (!state.typeBySlug[slug]) state.typeBySlug[slug] = type;
    });
    state.hasLogs = !!counts[LOG_TYPE];
    state.defaultType = types.length >= 2 && state.hasLogs ? TYPE_CONTENT : TYPE_ALL;
    if (!typeSelect || !typeField) return;
    if (types.length < 2) {
      state.hasTypeControl = false;
      typeField.hidden = true;
      return;
    }
    state.hasTypeControl = true;
    typeField.hidden = false;
    typeSelect.textContent = '';
    function add(value, label, parent) {
      var option = document.createElement('option');
      option.value = value;
      option.textContent = label;
      (parent || typeSelect).appendChild(option);
    }
    if (state.hasLogs) add(TYPE_CONTENT, 'Content pages (no logs)');
    add(TYPE_ALL, 'All types');
    var common = types.slice(0, 10);
    var rare = types.slice(10);
    if (common.length) {
      var commonGroup = document.createElement('optgroup');
      commonGroup.label = 'Common types';
      typeSelect.appendChild(commonGroup);
      common.forEach(function (type) {
        add(type, type, commonGroup);
      });
    }
    if (rare.length) {
      var rareGroup = document.createElement('optgroup');
      rareGroup.label = 'Other types';
      typeSelect.appendChild(rareGroup);
      rare.forEach(function (type) {
        add(type, type, rareGroup);
      });
    }
  }

  // readScopeState applies the wiki and type scope before the visible graph is
  // built. It returns true when either dimension changed, so a popstate can
  // rebuild the drawing instead of only changing the controls.
  function readScopeState(params) {
    var site = params.get('site') || '';
    var focusID = params.get('focus');
    var focusNode = focusID && state.nodeByID[focusID] ? state.nodeByID[focusID] : null;
    // A focus link from a page names a node, not a wiki. Open the wiki that
    // owns the node instead of the wiki map, so the local graph still works.
    if (!site && focusNode && focusNode.siteKey) site = focusNode.siteKey;
    var siteChanged = site !== state.site;
    state.siteMissing = !!site && !state.siteByKey[site];
    state.site = state.siteMissing ? '' : site;
    if (state.siteMissing) siteChanged = true;
    state.siteTitle = state.site && state.siteByKey[state.site] ? state.siteByKey[state.site].title : '';

    var raw = params.get('type') || '';
    var next = state.defaultType;
    state.typeMissing = false;
    if (raw === TYPE_ALL) {
      next = TYPE_ALL;
    } else if (raw === TYPE_CONTENT && state.hasLogs) {
      next = TYPE_CONTENT;
    } else if (raw === TYPE_CONTENT && !state.hasLogs) {
      next = TYPE_ALL;
    } else if (raw && state.typeBySlug[raw]) {
      next = state.typeBySlug[raw];
    } else if (raw) {
      state.typeMissing = true;
    }
    // A focused page is the reason the reader followed the link. If the
    // default type scope would hide it, widen the scope rather than answering
    // "Focus node not found" for a page the link named exactly.
    if (focusNode && focusNode.kind === 'page') {
      var focusType = focusNode.type || 'Untyped';
      var hiddenByType = (next === TYPE_CONTENT && focusType === LOG_TYPE) ||
        (next !== TYPE_ALL && next !== TYPE_CONTENT && focusType !== next);
      if (hiddenByType) next = TYPE_ALL;
    }
    if (focusNode && focusNode.kind === 'tag' && !state.showTagHubs) {
      state.showTagHubs = true;
      if (tagHubsCheck) tagHubsCheck.checked = true;
    }
    var typeChanged = next !== state.typeFilter;
    state.typeFilter = next;
    return siteChanged || typeChanged;
  }

  function applyScopeControls() {
    if (siteSelect && siteField && !siteField.hidden) siteSelect.value = state.site;
    if (typeSelect && typeField && !typeField.hidden) typeSelect.value = state.typeFilter;
  }

  function siteMatches(n) {
    return !state.site || siteKeyOf(n) === state.site;
  }

  function typeMatches(n) {
    if (state.typeFilter === TYPE_ALL) return true;
    if (n.kind !== 'page') return false;
    if (n.stub) return state.typeFilter === TYPE_CONTENT;
    if (state.typeFilter === TYPE_CONTENT) return (n.type || 'Untyped') !== LOG_TYPE;
    return (n.type || 'Untyped') === state.typeFilter;
  }

  function siteGroupKey(key) {
    var at = key.indexOf('/');
    return at === -1 ? '' : key.slice(0, at);
  }

  // buildSiteMap is the first screen of a tree: one node per wiki, sized by its
  // page count, with a cross-wiki link as an edge between the two wikis. It is
  // derived here rather than written into graph.json, which stays a catalogue
  // of pages and tags.
  function buildSiteMap() {
    var sites = Object.keys(state.siteByKey).map(function (key) {
      return state.siteByKey[key];
    }).sort(function (a, b) {
      var aa = siteGroupKey(a.key) || '\uffff';
      var bb = siteGroupKey(b.key) || '\uffff';
      return aa.localeCompare(bb) || a.title.localeCompare(b.title) || a.key.localeCompare(b.key);
    });
    var bySite = Object.create(null);
    var titleCounts = Object.create(null);
    sites.forEach(function (site) { titleCounts[site.title] = (titleCounts[site.title] || 0) + 1; });
    var nodes = sites.map(function (site, i) {
      var groupKey = siteGroupKey(site.key);
      var short = site.title;
      if (titleCounts[site.title] > 1) {
        var at = site.key.lastIndexOf('/');
        var parent = at === -1 ? '' : site.key.slice(0, at).split('/').pop();
        short = site.title + ' (' + (parent ? groupLabel(parent) : site.key) + ')';
      }
      var node = {
        id: 'site:' + site.key,
        title: site.title,
        short: short,
        url: '',
        kind: 'site',
        section: '',
        sectionID: '',
        tags: [],
        tagSlugs: [],
        stub: false,
        type: '',
        status: '',
        site: site.title,
        siteKey: site.key,
        groupKey: groupKey,
        groupLabel: groupKey ? groupLabel(groupKey) : 'Top level',
        pages: site.pages,
        tagCount: 0,
        matched: true,
        degree: 0,
        x: 0,
        y: 0,
        vx: 0,
        vy: 0,
        index: i,
        el: null,
        circle: null,
        fixed: false
      };
      bySite[site.key] = node;
      return node;
    });
    state.allNodes.forEach(function (n) {
      if (n.kind !== 'tag') return;
      var node = bySite[n.siteKey];
      if (node) node.tagCount += 1;
    });

    var pairs = Object.create(null);
    state.allEdges.forEach(function (e) {
      if (e.kind !== 'link') return;
      var fromKey = siteKeyOf(e.from);
      var toKey = siteKeyOf(e.to);
      if (!fromKey || !toKey || fromKey === toKey) return;
      var a = bySite[fromKey];
      var b = bySite[toKey];
      if (!a || !b) return;
      var key = fromKey < toKey ? fromKey + '\x00' + toKey : toKey + '\x00' + fromKey;
      if (!pairs[key]) pairs[key] = { from: fromKey < toKey ? a : b, to: fromKey < toKey ? b : a, count: 0 };
      pairs[key].count += 1;
    });
    var edges = Object.keys(pairs).map(function (key) {
      var pair = pairs[key];
      return { from: pair.from, to: pair.to, kind: 'link', anchor: '', text: '', count: pair.count };
    });

    state.mapGroups = Object.create(null);
    nodes.forEach(function (n) {
      (state.mapGroups[n.groupKey] || (state.mapGroups[n.groupKey] = [])).push(n);
    });
    state.scopeNodes = nodes;
    state.nodes = nodes;
    state.edges = edges;
    state.hubIDs = Object.create(null);
    state.logHidden = 0;
    state.selectedTags = [];
    state.adj = Object.create(null);
    nodes.forEach(function (n) { state.adj[n.id] = []; });
    edges.forEach(function (e) {
      e.from.degree += 1;
      e.to.degree += 1;
      state.adj[e.from.id].push({ node: e.to, dir: 'out', kind: e.kind });
      state.adj[e.to.id].push({ node: e.from, dir: 'in', kind: e.kind });
    });
    fillPathOptions();
  }

  function setMapControls() {
    var map = state.siteMap;
    if (map && !state.mapActive) {
      state.labelsPrev = labels.checked;
      labels.checked = true;
    }
    if (!map && state.mapActive) {
      labels.checked = state.labelsPrev;
    }
    state.mapActive = map;
    if (kindField) kindField.hidden = map;
    if (sectionsField) sectionsField.hidden = map;
    if (tagHubsField) tagHubsField.hidden = map;
    if (labelsField) labelsField.hidden = map;
    if (displayMenu) displayMenu.hidden = map;
    if (typeField) typeField.hidden = map || !state.hasTypeControl;
    if (tagsDetails) tagsDetails.hidden = map;
    if (pathBox) pathBox.hidden = map;
    app.classList.toggle('hide-labels', !labels.checked && !map);
  }

  function openSite(key) {
    if (!key || !state.siteByKey[key]) return;
    var wasMap = state.siteMap;
    state.site = key;
    state.siteTitle = state.siteByKey[key].title;
    state.siteMissing = false;
    state.selectedTags = [];
    if (wasMap) filter.value = '';
    if (siteSelect) siteSelect.value = key;
    relayoutGraph(true, 'push');
    // The map node and its list row disappear with the rebuild. Put the
    // keyboard reader on the first page of the wiki instead of <body>.
    var first = listNodes ? listNodes.querySelector('.graph-list-node') : null;
    if (first) first.focus();
    else if (siteSelect) siteSelect.focus();
  }

  function initTagFilter() {
    state.tagBySlug = Object.create(null);
    state.scopeNodes.forEach(function (n) {
      if (n.kind !== 'tag') return;
      var slug = tagSlugOfNode(n);
      if (!slug) return;
      if (!state.tagBySlug[slug]) {
        state.tagBySlug[slug] = { slug: slug, title: n.title, count: 0 };
      }
    });
    state.scopeNodes.forEach(function (n) {
      if (n.kind !== 'page' || n.stub) return;
      n.tagSlugs.forEach(function (slug) {
        if (state.tagBySlug[slug]) state.tagBySlug[slug].count += 1;
      });
    });
    renderTagMenu();
    updateTagSummary();
  }

  function initTagMenu() {
    if (!tagsMenu || tagsList) return;
    var controls = document.createElement('div');
    controls.className = 'graph-tags-controls';
    var searchLabel = document.createElement('label');
    searchLabel.className = 'graph-tags-search';
    var search = document.createElement('input');
    search.type = 'search';
    search.id = 'graphTagSearch';
    search.placeholder = 'Find a tag';
    search.autocomplete = 'off';
    search.spellcheck = false;
    search.setAttribute('aria-label', 'Find a tag');
    search.addEventListener('input', renderTagMenu);
    searchLabel.appendChild(search);
    var singlesLabel = document.createElement('label');
    singlesLabel.className = 'graph-tags-singles';
    var singles = document.createElement('input');
    singles.type = 'checkbox';
    singles.id = 'graphTagSingles';
    singles.addEventListener('change', renderTagMenu);
    var singlesText = document.createElement('span');
    singlesText.textContent = 'One-off tags';
    singlesLabel.appendChild(singles);
    singlesLabel.appendChild(singlesText);
    controls.appendChild(searchLabel);
    controls.appendChild(singlesLabel);
    tagsMenu.appendChild(controls);
    tagsList = document.createElement('div');
    tagsList.id = 'graphTagsList';
    tagsMenu.appendChild(tagsList);
    tagSearch = search;
    tagSingles = singles;
  }

  function renderTagMenu() {
    if (!tagsMenu) return;
    initTagMenu();
    if (!tagsList) return;
    tagsList.textContent = '';
    var query = tagSearch ? tagSearch.value.trim().toLowerCase() : '';
    var showSingles = !!(tagSingles && tagSingles.checked);
    var slugs = Object.keys(state.tagBySlug);
    var missing = state.selectedTags.filter(function (slug) {
      return !state.tagBySlug[slug];
    });
    if (!slugs.length && !missing.length) {
      var empty = document.createElement('p');
      empty.className = 'graph-tags-empty';
      empty.textContent = 'No tags in this bundle.';
      tagsList.appendChild(empty);
      return;
    }
    var all = slugs.concat(missing);
    all.sort(function (a, b) {
      var aSelected = state.selectedTags.indexOf(a) !== -1;
      var bSelected = state.selectedTags.indexOf(b) !== -1;
      if (aSelected !== bSelected) return aSelected ? -1 : 1;
      var aTag = state.tagBySlug[a];
      var bTag = state.tagBySlug[b];
      var aCount = aTag ? aTag.count : -1;
      var bCount = bTag ? bTag.count : -1;
      if (aCount !== bCount) return bCount - aCount;
      return tagLabel(a).localeCompare(tagLabel(b));
    });
    var shown = 0;
    all.forEach(function (slug) {
      var tag = state.tagBySlug[slug];
      var selected = state.selectedTags.indexOf(slug) !== -1;
      // A selected tag stays visible so it can be removed even when the search
      // or the one-off filter would hide it.
      if (!selected) {
        if (!tag) return;
        // A search asks for a name, including a one-off tag by name. The
        // one-off filter is a default browsing scope, not a search filter.
        if (!showSingles && tag.count <= 1 && !query) return;
        if (query && (tag.title + ' ' + slug).toLowerCase().indexOf(query) === -1) return;
      }
      var label = document.createElement('label');
      label.className = 'graph-tag-option' + (tag ? '' : ' is-missing');
      var box = document.createElement('input');
      box.type = 'checkbox';
      box.value = slug;
      box.checked = selected;
      var text = document.createElement('span');
      text.textContent = tag ? tag.title : '#' + slug;
      var count = document.createElement('small');
      count.textContent = tag ? String(tag.count) : 'not in graph';
      label.appendChild(box);
      label.appendChild(text);
      label.appendChild(count);
      tagsList.appendChild(label);
      shown += 1;
    });
    if (!shown) {
      var none = document.createElement('p');
      none.className = 'graph-tags-empty';
      none.textContent = query ? 'No tags match.' : 'No tags in this view.';
      tagsList.appendChild(none);
    }
    if (tagsDetails && tagsDetails.open) positionTagsMenu();
  }

  function updateTagSummary() {
    if (!tagsSummary) return;
    var count = state.selectedTags.length;
    if (!count) {
      tagsSummary.textContent = 'Tags: any';
      tagsSummary.removeAttribute('title');
      return;
    }
    if (count === 1) {
      tagsSummary.textContent = 'Tags: ' + tagLabel(state.selectedTags[0]);
    } else {
      tagsSummary.textContent = 'Tags: ' + count + ' selected';
    }
    tagsSummary.title = state.selectedTags.map(tagLabel).join(', ');
  }

  // The list is the non-visual path through the same visible set. It filters
  // by focus as well as by the controls, rebuilds only when that set changes,
  // and keeps one roving tab stop among its node buttons.
  function renderList() {
    if (!listNodes || !listEdges) return;
    var active = document.activeElement;
    var activeInList = !!active && ((listNodes && listNodes.contains(active)) ||
      (listEdges && listEdges.contains(active)));
    var activeID = active && active.classList && active.classList.contains('graph-list-node')
      ? active.getAttribute('data-id') : '';

    var allNodes = state.nodes.filter(listVisible).slice();
    allNodes.sort(function (a, b) {
      if (state.siteMap) {
        var byGroup = (a.groupLabel || '').localeCompare(b.groupLabel || '');
        if (byGroup) return byGroup;
        return a.short.localeCompare(b.short) || a.siteKey.localeCompare(b.siteKey);
      }
      var bySite = siteTitleOf(a).localeCompare(siteTitleOf(b)) ||
        siteKeyOf(a).localeCompare(siteKeyOf(b));
      if (bySite) return bySite;
      var bySection = listSectionLabel(a).localeCompare(listSectionLabel(b));
      if (bySection) return bySection;
      var byKind = listRank(a) - listRank(b);
      if (byKind) return byKind;
      var byName = a.short.localeCompare(b.short);
      if (byName) return byName;
      var byTitle = a.title.localeCompare(b.title);
      return byTitle || a.id.localeCompare(b.id);
    });
    var allEdges = state.edges.filter(function (edge) {
      return listVisible(edge.from) && listVisible(edge.to);
    }).slice();
    allEdges.sort(function (a, b) {
      var byFrom = a.from.short.localeCompare(b.from.short);
      if (byFrom) return byFrom;
      var byTo = a.to.short.localeCompare(b.to.short);
      if (byTo) return byTo;
      return a.kind.localeCompare(b.kind);
    });

    var nodes = cappedListNodes(allNodes);
    if (!state.listAllNodes && state.selected &&
        allNodes.indexOf(state.selected) !== -1 && nodes.indexOf(state.selected) === -1) {
      nodes = nodes.slice(0, nodes.length - 1);
      nodes.push(state.selected);
    }
    var edges = state.listAllEdges ? allEdges : allEdges.slice(0, LIST_EDGE_LIMIT);
    if (listStatus) {
      if (state.siteMap) {
        listStatus.textContent = nodes.length === allNodes.length
          ? formatCount(allNodes.length) + (allNodes.length === 1 ? ' wiki.' : ' wikis.')
          : 'Showing ' + formatCount(nodes.length) + ' of ' + formatCount(allNodes.length) + ' wikis.';
      } else {
        var parts = [];
        if (nodes.length !== allNodes.length) {
          parts.push(formatCount(nodes.length) + ' of ' + formatCount(allNodes.length) + ' nodes');
        } else {
          parts.push(formatCount(allNodes.length) + (allNodes.length === 1 ? ' node' : ' nodes'));
        }
        if (edges.length !== allEdges.length) {
          parts.push(formatCount(edges.length) + ' of ' + formatCount(allEdges.length) + ' edges');
        } else {
          parts.push(formatCount(allEdges.length) + (allEdges.length === 1 ? ' edge' : ' edges'));
        }
        var capped = nodes.length !== allNodes.length || edges.length !== allEdges.length;
        listStatus.textContent = (capped ? 'Showing ' : '') + parts.join(', ') + '.';
      }
    }
    if (listNodesTitle) {
      listNodesTitle.textContent = (state.siteMap ? 'Wikis (' : 'Nodes (') + formatCount(allNodes.length) + ')';
    }
    if (listEdgesTitle) listEdgesTitle.textContent = 'Edges (' + formatCount(allEdges.length) + ')';

    listNodes.textContent = '';
    if (!allNodes.length) {
      listNodes.appendChild(listEmpty('nodes'));
    }
    var lastSite = null;
    var lastSection = '';
    nodes.forEach(function (n) {
      var siteKey = siteKeyOf(n);
      if (state.siteMap) {
        if ((n.groupLabel || '') !== lastSection) {
          listNodes.appendChild(listHeading(n.groupLabel || 'Top level', 'graph-list-site'));
          lastSection = n.groupLabel || 'Top level';
        }
      } else {
        if (!state.site && isTreeCatalogue() && siteKey !== lastSite) {
          var pages = state.sitePages[siteKey] || 0;
          listNodes.appendChild(listHeading(
            listSiteLabel(n) + ' \u00b7 ' + formatCount(pages) + (pages === 1 ? ' page' : ' pages'),
            'graph-list-site'
          ));
          lastSite = siteKey;
          lastSection = '';
        }
        var section = listSectionLabel(n);
        if (section !== lastSection) {
          listNodes.appendChild(listHeading(section, 'graph-list-section-label'));
          lastSection = section;
        }
      }
      var links = connections(n);
      var item = document.createElement('li');
      item.className = 'graph-list-item';
      var button = document.createElement('button');
      button.type = 'button';
      button.className = 'graph-list-node';
      button.setAttribute('data-id', n.id);
      button.setAttribute('aria-label',
        nodeAction(n) + n.short + ', ' + listKind(n));
      button.textContent = n.short;
      if (n.short !== n.title) button.title = n.title;
      if (state.selected === n) {
        item.classList.add('is-selected');
        button.setAttribute('aria-current', 'true');
      }
      button.addEventListener('click', function () { select(n, true); });
      item.appendChild(button);

      var meta = document.createElement('p');
      meta.className = 'graph-list-meta';
      var kind = document.createElement('span');
      kind.textContent = listKind(n);
      var counts = document.createElement('span');
      counts.textContent = links.linksIn + ' in / ' + links.linksOut + ' out';
      meta.appendChild(kind);
      meta.appendChild(counts);
      if (n.kind === 'page' && !n.stub) {
        var trustTag = document.createElement('span');
        trustTag.className = 'graph-list-trust';
        var label = n.drifted ? 'drifted' : n.stale ? 'stale' : (n.trust || 'unverified');
        trustTag.textContent = label;
        meta.appendChild(trustTag);
      }
      if (n.tags.length) {
        var tags = document.createElement('span');
        tags.className = 'graph-list-tags';
        tags.textContent = n.tags.map(function (tag) { return '#' + tag; }).join(' ');
        meta.appendChild(tags);
      }
      item.appendChild(meta);
      listNodes.appendChild(item);
    });
    if (nodes.length < allNodes.length) {
      var nodeMore = document.createElement('li');
      nodeMore.className = 'graph-list-more-row';
      var nodeButton = document.createElement('button');
      nodeButton.type = 'button';
      nodeButton.className = 'graph-list-more';
      nodeButton.textContent = 'Show all ' + allNodes.length + ' nodes';
      nodeButton.addEventListener('click', function () {
        state.listAllNodes = true;
        renderList();
        var shown = listNodes.querySelectorAll('.graph-list-node');
        if (shown[nodes.length]) {
          Array.prototype.forEach.call(shown, function (button) { button.tabIndex = -1; });
          shown[nodes.length].tabIndex = 0;
          shown[nodes.length].focus();
        }
      });
      nodeMore.appendChild(nodeButton);
      listNodes.appendChild(nodeMore);
    }

    listEdges.textContent = '';
    if (!allEdges.length) {
      listEdges.appendChild(listEmpty('edges'));
    }
    edges.forEach(function (edge) {
      var item = document.createElement('li');
      item.className = 'graph-list-edge';
      var cross = edge.from.siteKey && edge.to.siteKey &&
        edge.from.siteKey !== edge.to.siteKey;
      if (cross) item.classList.add('is-cross-site');
      var from = document.createElement('span');
      from.className = 'graph-list-edge-node';
      from.textContent = edge.from.short;
      if (edge.from.short !== edge.from.title) from.title = edge.from.title;
      var action = document.createElement('span');
      action.className = 'graph-list-edge-action';
      action.textContent = edge.kind === 'tag' ? 'tagged'
        : edge.kind === 'path' ? 'references'
        : (state.siteMap && edge.count ? 'connects' : 'links to');
      var to = document.createElement('span');
      to.className = 'graph-list-edge-node';
      to.textContent = edge.to.short;
      if (edge.to.short !== edge.to.title) to.title = edge.to.title;
      var type = document.createElement('span');
      type.className = 'graph-list-edge-kind';
      type.textContent = cross ? 'cross-wiki' : edge.kind;
      if (edge.kind === 'path' && edge.field) type.textContent += ' ' + edge.field;
      if (state.siteMap && edge.count) type.textContent += ' \u00d7' + edge.count;
      else if (edge.count > 1) type.textContent += ' \u00d7' + edge.count;
      item.appendChild(from);
      item.appendChild(action);
      item.appendChild(to);
      item.appendChild(type);
      if (edge.anchor) {
        var anchor = document.createElement('span');
        anchor.className = 'graph-list-edge-anchor';
        anchor.textContent = '#' + edge.anchor;
        item.appendChild(anchor);
      }
      if (edge.text) {
        var text = document.createElement('span');
        text.className = 'graph-list-edge-text';
        text.textContent = '\u201c' + edge.text + '\u201d';
        item.appendChild(text);
      }
      listEdges.appendChild(item);
    });
    if (edges.length < allEdges.length) {
      var edgeMore = document.createElement('li');
      edgeMore.className = 'graph-list-more-row';
      var edgeButton = document.createElement('button');
      edgeButton.type = 'button';
      edgeButton.className = 'graph-list-more';
      edgeButton.textContent = 'Show all ' + allEdges.length + ' edges';
      edgeButton.addEventListener('click', function () {
        state.listAllEdges = true;
        renderList();
        if (listEdgesTitle) {
          listEdgesTitle.tabIndex = -1;
          listEdgesTitle.focus();
        }
      });
      edgeMore.appendChild(edgeButton);
      listEdges.appendChild(edgeMore);
    }

    var target = syncListTabbable(activeID);
    if (activeInList) {
      if (!target) target = listNodes.querySelector('.graph-list-node');
      if (!target && listNodesTitle) {
        listNodesTitle.tabIndex = -1;
        target = listNodesTitle;
      }
      if (target) target.focus();
    }
  }

  function listVisible(n) {
    return !!n.matched && (!state.focus || state.focus[n.id] != null);
  }

  function listEmpty(what) {
    var hasFilters = !!state.query || kind.value !== 'all' || state.selectedTags.length > 0 ||
      !!state.site || state.typeFilter !== TYPE_ALL;
    var item = document.createElement('li');
    item.className = 'graph-list-empty';
    if (state.focus) {
      item.textContent = hasFilters
        ? 'No ' + what + ' in this focus match the filters.'
        : 'No ' + what + ' are in this focus.';
    } else if (hasFilters) {
      item.textContent = 'No ' + what + ' match the current filters.';
    } else {
      item.textContent = 'This graph has no ' + what + '.';
    }
    return item;
  }

  function listRank(n) {
    if (n.kind === 'tag') return 1;
    return n.stub ? 2 : 0;
  }

  function listSectionLabel(n) {
    if (n.kind === 'site') return n.groupLabel || 'Top level';
    if (n.kind === 'tag') return 'Tags';
    if (n.stub) return 'Missing pages';
    return n.section || 'Overview';
  }

  function listSiteLabel(n) {
    return siteTitleOf(n) || 'This wiki';
  }

  function listHeading(text, className) {
    var item = document.createElement('li');
    item.className = 'graph-list-heading';
    item.setAttribute('role', 'presentation');
    var label = document.createElement('p');
    label.className = className;
    label.textContent = text;
    item.appendChild(label);
    return item;
  }

  // The first list page should show every wiki, not the first 200 rows of an
  // alphabetical catalogue. A tree spreads the cap over its wikis; a scoped
  // wiki spends the whole page on that wiki.
  function cappedListNodes(allNodes) {
    if (state.listAllNodes || state.siteMap) return allNodes;
    var siteCount = Object.keys(state.siteByKey).length;
    if (state.site || siteCount < 2) return allNodes.slice(0, LIST_NODE_LIMIT);
    var per = Math.max(1, Math.floor(LIST_NODE_LIMIT / siteCount));
    var keep = Object.create(null);
    var counts = Object.create(null);
    var kept = 0;
    allNodes.forEach(function (n) {
      var key = siteKeyOf(n);
      var count = counts[key] || 0;
      if (count >= per) return;
      counts[key] = count + 1;
      keep[n.id] = true;
      kept += 1;
    });
    if (kept < LIST_NODE_LIMIT) {
      allNodes.forEach(function (n) {
        if (kept >= LIST_NODE_LIMIT || keep[n.id]) return;
        keep[n.id] = true;
        kept += 1;
      });
    }
    return allNodes.filter(function (n) { return keep[n.id]; });
  }

  function listKind(n) {
    if (n.kind === 'site') {
      return 'Wiki / ' + countText(n.pages, 'page', 'pages') + ' / ' +
        countText(n.tagCount, 'tag', 'tags');
    }
    if (n.kind === 'tag') return 'Tag hub';
    if (n.stub) return 'Missing page';
    var bits = ['Page'];
    if (n.section) bits.push(n.section);
    if (n.type) bits.push(n.type);
    return bits.join(' / ');
  }

  function nodeAction(n) {
    return n.kind === 'site' ? 'Open ' : 'Select ';
  }

  function listButtons() {
    return Array.prototype.slice.call(listNodes.querySelectorAll('.graph-list-node'));
  }

  function syncListTabbable(preferredID) {
    if (!listNodes) return null;
    var buttons = listButtons();
    if (!buttons.length) return null;
    var chosen = null;
    if (preferredID) {
      chosen = buttons.filter(function (button) {
        return button.getAttribute('data-id') === preferredID;
      })[0] || null;
    }
    if (!chosen && state.selected) {
      chosen = buttons.filter(function (button) {
        return button.getAttribute('data-id') === state.selected.id;
      })[0] || null;
    }
    if (!chosen) chosen = buttons[0];
    buttons.forEach(function (button) {
      button.tabIndex = button === chosen ? 0 : -1;
    });
    return chosen;
  }

  function updateListSelection(n) {
    if (!listNodes) return;
    Array.prototype.forEach.call(listNodes.querySelectorAll('.graph-list-node'), function (button) {
      var selected = !!n && button.getAttribute('data-id') === n.id;
      if (button.parentNode) button.parentNode.classList.toggle('is-selected', selected);
      if (selected) button.setAttribute('aria-current', 'true');
      else button.removeAttribute('aria-current');
    });
    var active = document.activeElement;
    var preferred = active && active.classList && active.classList.contains('graph-list-node')
      ? active.getAttribute('data-id') : '';
    syncListTabbable(preferred);
  }

  function showListUnavailable(message) {
    if (listStatus) listStatus.textContent = message;
    if (listNodes) listNodes.textContent = '';
    if (listEdges) listEdges.textContent = '';
    if (listNodesTitle) listNodesTitle.textContent = 'Nodes';
    if (listEdgesTitle) listEdgesTitle.textContent = 'Edges';
  }

  // Keep the menu inside the viewport. The CSS anchors it left; this shifts it
  // only when its right edge would cross the viewport padding.
  function positionTagsMenu() {
    if (!tagsDetails || !tagsMenu || !tagsDetails.open) return;
    tagsMenu.style.left = '';
    tagsMenu.style.right = '';
    var parent = tagsDetails.getBoundingClientRect();
    var box = tagsMenu.getBoundingClientRect();
    var margin = 16;
    var viewport = document.documentElement.clientWidth || window.innerWidth;
    var left = parent.left;
    if (left + box.width > viewport - margin) left = viewport - margin - box.width;
    if (left < margin) left = margin;
    tagsMenu.style.left = (left - parent.left) + 'px';
    tagsMenu.style.right = 'auto';
  }

  // readURLState applies the shareable dimensions to the controls. Focus is
  // returned for the caller because the first load has to wait for layout,
  // while a popstate can apply it to the finished drawing immediately.
  function readURLState(params) {
    var k = params.get('kind');
    if (!state.showTagHubs && k === 'tag') k = 'all';
    kind.value = (k === 'page' || k === 'tag' || k === 'stub') ? k : 'all';
    filter.value = params.get('q') || '';
    if (trustCheck) {
      trustCheck.checked = params.get('color') === 'trust';
      applyTrustMode();
    }
    var wanted = params.getAll('tag').map(function (value) {
      return tagSlug(String(value).trim());
    }).filter(function (value) { return !!value; });
    var selected = [];
    wanted.forEach(function (slug) {
      if (selected.indexOf(slug) === -1) selected.push(slug);
    });
    state.selectedTags = state.siteMap ? [] : selected;
    renderTagMenu();
    updateTagSummary();

    var id = params.get('focus');
    if (!id) return null;
    var node = state.nodeByID[id];
    if (!node || state.adj[id] === undefined) return { missing: true };
    var hops = parseInt(params.get('depth') || '1', 10);
    hops = Math.max(1, Math.min(3, isNaN(hops) ? 1 : hops));
    return { node: node, hops: hops };
  }

  function syncURL(mode) {
    var url = new URL(window.location.href);
    var params = url.searchParams;
    params.delete('focus');
    params.delete('depth');
    params.delete('kind');
    params.delete('q');
    params.delete('tag');
    params.delete('site');
    params.delete('type');
    params.delete('color');
    if (trustCheck && trustCheck.checked) params.set('color', 'trust');
    var focus = null;
    if (!state.siteMap) {
      if (state.selected && state.focus) {
        focus = { id: state.selected.id, hops: state.focusHops || 1 };
      } else if (state.pendingFocus) {
        focus = { id: state.pendingFocus.node.id, hops: state.pendingFocus.hops };
      }
      if (focus) {
        params.set('focus', focus.id);
        params.set('depth', String(focus.hops));
      }
    }
    if (state.site) params.set('site', state.site);
    if (!state.siteMap) {
      if (state.typeFilter !== state.defaultType) {
        if (state.typeFilter === TYPE_ALL || state.typeFilter === TYPE_CONTENT) {
          params.set('type', state.typeFilter);
        } else {
          params.set('type', typeSlug(state.typeFilter));
        }
      }
      if (kind.value !== 'all') params.set('kind', kind.value);
    }
    var q = filter.value.trim();
    if (q) params.set('q', q);
    if (!state.siteMap) {
      state.selectedTags.slice().sort().forEach(function (slug) {
        params.append('tag', slug);
      });
    }
    var next = url.pathname + url.search + url.hash;
    var current = window.location.pathname + window.location.search + window.location.hash;
    if (next === current) return;
    try {
      if (mode === 'push') window.history.pushState(null, '', next);
      else window.history.replaceState(null, '', next);
    } catch (e) {
      // file:// history is available in current Firefox and Chrome. A browser
      // that refuses it still keeps the controls and the drawing usable.
    }
  }

  function applyURLState() {
    state.pendingFocus = null;
    var params = new URLSearchParams(window.location.search);
    var scoped = readScopeState(params);
    applyScopeControls();
    if (scoped) relayoutGraph(true, false);
    var next = readURLState(params);
    state.focusMissing = !!(next && next.missing);
    applyFilter();
    if (next && next.node) {
      select(next.node, true, next.hops, true);
    } else {
      clearSelection(true);
    }
  }

  function inlineCatalogue() {
    var el = document.getElementById('graphData');
    return el ? (el.textContent || '').trim() : '';
  }

  function load() {
    var text = inlineCatalogue();
    if (text) {
      start(text);
      return;
    }
    setStatus('Loading the graph...');
    fetch(base + 'graph.json', { headers: { Accept: 'application/json' } })
      .then(function (res) {
        if (!res.ok) throw new Error('HTTP ' + res.status);
        return res.text();
      })
      .then(function (raw) { start(raw); })
      .catch(function (err) {
        var detail = err && err.message ? err.message : 'the request failed';
        setStatus('The graph could not be loaded (' + detail + '). The raw file is at ' + base + 'graph.json.', true);
        showListUnavailable('The list is unavailable because the graph could not be loaded.');
      });
  }

  function start(raw) {
    var data;
    try {
      data = JSON.parse(raw);
    } catch (e) {
      setStatus('The graph catalogue is not valid JSON.', true);
      showListUnavailable('The list is unavailable because the graph is not valid JSON.');
      return;
    }
    if (!data || data.version !== 1 || !Array.isArray(data.nodes) || !Array.isArray(data.edges)) {
      setStatus('The graph catalogue has a shape this view does not know (expected version 1).', true);
      showListUnavailable('The list is unavailable because the graph has an unknown shape.');
      return;
    }

    state.raw = raw;
    state.allNodes = data.nodes.map(function (n, i) {
      var nodeTags = Array.isArray(n.tags) ? n.tags.map(String) : [];
      return {
        id: String(n.id || ''),
        title: String(n.title || n.id || ''),
        short: String(n.label || n.title || n.id || ''),
        url: n.url ? String(n.url) : '',
        kind: n.kind === 'tag' ? 'tag' : 'page',
        section: n.section ? String(n.section) : '',
        sectionID: n.sectionId ? String(n.sectionId) : '',
        tags: nodeTags,
        tagSlugs: uniqueTagSlugs(nodeTags),
        stub: !!n.stub,
        type: n.type ? String(n.type) : '',
        status: n.status ? String(n.status) : '',
        site: n.site ? String(n.site) : '',
        siteKey: n.siteKey ? String(n.siteKey) : '',
        matched: true,
        degree: 0,
        x: 0,
        y: 0,
        vx: 0,
        vy: 0,
        index: i,
        el: null,
        circle: null,
        fixed: false
      };
    });

    state.legacySections = !state.allNodes.some(function (n) {
      return n.kind === 'page' && n.sectionID;
    });
    var byId = Object.create(null);
    state.allNodes.forEach(function (n) { byId[n.id] = n; });
    state.nodeByID = byId;
    state.allEdges = [];
    data.edges.forEach(function (e) {
      var from = byId[e.from];
      var to = byId[e.to];
      if (!from || !to) return;
      state.allEdges.push({
        from: from,
        to: to,
        kind: e.kind === 'tag' ? 'tag' : e.kind === 'previous' ? 'previous' : e.kind === 'next' ? 'next' : e.kind === 'path' ? 'path' : 'link',
        field: e.field ? String(e.field) : '',
        anchor: e.anchor ? String(e.anchor) : '',
        text: e.text ? String(e.text) : ''
      });
    });

    initSiteControl();
    initTypeControl();

    // A large catalogue opens with tag hubs collapsed. The checkbox carries
    // the choice for this visit; the tag filter keeps working without them.
    state.showTagHubs = state.allNodes.length <= TAG_HUB_LIMIT;
    if (tagHubsCheck) tagHubsCheck.checked = state.showTagHubs;
    state.clusterSections = sectionsCheck ? sectionsCheck.checked : true;

    var params = new URLSearchParams(window.location.search);
    readScopeState(params);
    applyScopeControls();
    buildVisibleGraph();

    if (!state.nodes.length) {
      setStatus(state.site || state.typeFilter !== TYPE_ALL
        ? 'No nodes match the selected wiki and type.'
        : 'The catalogue is empty. Add pages to the bundle and render again.');
      renderList();
      return;
    }

    initTagFilter();
    updateTagKindOption();
    var initial = readURLState(params);
    if (initial && initial.node) {
      state.pendingFocus = { node: initial.node, hops: initial.hops };
    } else if (initial && initial.missing) {
      state.focusMissing = true;
    }
    state.anchor = starterPage();

    download.disabled = false;
    sizeWorld();
    layoutInitial();
    draw();
    simulateThenRender();
  }

  // The drawing and the list share one visible graph. The complete catalogue
  // stays in allNodes/allEdges so collapsing tag hubs is a view change, not a
  // loss of the tag filter or of the data. Site and type are scopes: they
  // change which nodes exist, not only which ones are lit.
  function buildVisibleGraph() {
    state.siteMap = isTreeCatalogue() && !state.site &&
      Object.keys(state.siteByKey).length > 1;
    if (state.siteMap) {
      buildSiteMap();
      setMapControls();
      return;
    }
    var pages = state.allNodes.filter(function (n) {
      return n.kind !== 'tag' && siteMatches(n) && typeMatches(n);
    });
    var pageIDs = Object.create(null);
    pages.forEach(function (n) { pageIDs[n.id] = true; });

    // A tag hub belongs to the scope only when it tags a page in it. A type
    // scope that hides every page of a tag should not leave an isolated hub.
    var tagIDs = Object.create(null);
    state.allEdges.forEach(function (e) {
      if (e.kind === 'tag' && pageIDs[e.from.id] && e.to.kind === 'tag' && siteMatches(e.to)) {
        tagIDs[e.to.id] = true;
      }
    });
    var tags = state.allNodes.filter(function (n) {
      return n.kind === 'tag' && siteMatches(n) && tagIDs[n.id];
    });

    state.scopeNodes = pages.concat(tags);
    state.nodes = state.showTagHubs ? state.scopeNodes.slice() : pages.slice();
    var visible = Object.create(null);
    state.nodes.forEach(function (n, i) {
      n.degree = 0;
      n.index = i;
      visible[n.id] = true;
    });
    // Previous and next are catalogue edges for navigation and agent tools.
    // The drawing stays links, path fields and tags, so page order does not add
    // another 2n springs or a second set of lines.
    state.edges = state.allEdges.filter(function (e) {
      return visible[e.from.id] && visible[e.to.id] &&
        (e.kind === 'link' || e.kind === 'path' || e.kind === 'tag');
    });
    state.edges.forEach(function (e) {
      e.from.degree += 1;
      e.to.degree += 1;
    });
    state.logHidden = 0;
    if (state.typeFilter === TYPE_CONTENT) {
      state.allNodes.forEach(function (n) {
        if (n.kind === 'page' && !n.stub && siteMatches(n) && (n.type || 'Untyped') === LOG_TYPE) {
          state.logHidden += 1;
        }
      });
    }
    state.hubIDs = pageHubs();
    state.adj = Object.create(null);
    state.nodes.forEach(function (n) { state.adj[n.id] = []; });
    state.edges.forEach(function (e) {
      state.adj[e.from.id].push({ node: e.to, dir: 'out', kind: e.kind });
      state.adj[e.to.id].push({ node: e.from, dir: 'in', kind: e.kind });
    });
    fillPathOptions();
    setMapControls();
  }

  // A page is a hub when it sits in the busiest quarter of the connected
  // pages. Tags are always hubs. Ranking rather than a degree cutoff keeps
  // ties from turning every leaf page into a hub. The set follows the visible
  // graph, so hiding tag hubs does not leave page labels pointing at degrees
  // from a graph that is no longer on screen.
  function pageHubs() {
    var pages = state.nodes.filter(function (n) {
      return n.kind === 'page' && n.degree > 0;
    }).sort(function (a, b) {
      return b.degree - a.degree || a.title.localeCompare(b.title) ||
        a.id.localeCompare(b.id);
    });
    var hubs = Object.create(null);
    var limit = Math.ceil(pages.length * 0.25);
    for (var i = 0; i < limit; i++) hubs[pages[i].id] = true;
    return hubs;
  }

  function fillPathOptions() {
    if (!pathFrom || !pathTo) return;
    var pages = state.nodes.filter(function (n) {
      return n.kind === 'page' && !n.stub;
    }).sort(function (a, b) {
      var as = (a.site || '') + '\x00' + (a.section || '') + '\x00' + a.short;
      var bs = (b.site || '') + '\x00' + (b.section || '') + '\x00' + b.short;
      return as.localeCompare(bs);
    });
    var fromValue = pathFrom.value;
    var toValue = pathTo.value;
    pathFrom.textContent = '';
    pathTo.textContent = '';
    pages.forEach(function (n) {
      var option = document.createElement('option');
      option.value = n.id;
      option.textContent = n.short + (n.site ? ' (' + n.site + ')' : '');
      pathFrom.appendChild(option);
      pathTo.appendChild(option.cloneNode(true));
    });
    if (pages.some(function (n) { return n.id === fromValue; })) pathFrom.value = fromValue;
    else if (pages[0]) pathFrom.value = pages[0].id;
    if (pages.some(function (n) { return n.id === toValue; })) pathTo.value = toValue;
    else if (pages[1]) pathTo.value = pages[1].id;
    else if (pages[0]) pathTo.value = pages[0].id;
  }

  // Path finding uses link and path-field edges, undirected, so a page's
  // outgoing and incoming references both lead to a neighbour. Tags are hubs
  // rather than content, so they do not make a page-to-page path by themselves.
  function shortestPath(fromID, toID) {
    if (fromID === toID) return { nodes: [state.nodeByID[fromID]], edges: [] };
    var adjacency = Object.create(null);
    state.edges.forEach(function (e) {
      if (e.kind !== 'link' && e.kind !== 'path') return;
      (adjacency[e.from.id] || (adjacency[e.from.id] = [])).push({ edge: e, peer: e.to.id });
      (adjacency[e.to.id] || (adjacency[e.to.id] = [])).push({ edge: e, peer: e.from.id });
    });
    var queue = [fromID];
    var seen = Object.create(null);
    seen[fromID] = true;
    var previous = Object.create(null);
    while (queue.length) {
      var current = queue.shift();
      if (current === toID) break;
      (adjacency[current] || []).forEach(function (step) {
        if (seen[step.peer]) return;
        seen[step.peer] = true;
        previous[step.peer] = { from: current, edge: step.edge };
        queue.push(step.peer);
      });
    }
    if (!seen[toID]) return null;
    var nodes = [];
    var edges = [];
    for (var id = toID; ;) {
      nodes.push(state.nodeByID[id]);
      if (id === fromID) break;
      var step = previous[id];
      edges.push(step.edge);
      id = step.from;
    }
    nodes.reverse();
    edges.reverse();
    return { nodes: nodes, edges: edges };
  }

  function applyPath() {
    var active = !!state.path;
    app.classList.toggle('has-path', active);
    state.nodes.forEach(function (n) {
      if (n.el) n.el.classList.toggle('is-path', active && state.path.nodes.indexOf(n) !== -1);
    });
    state.edgeElements.forEach(function (item) {
      item.el.classList.toggle('is-path', active && state.path.edges.indexOf(item.edge) !== -1);
    });
    scheduleLabels();
    if (pathClear) pathClear.hidden = !active;
  }

  function clearPath(announce) {
    state.path = null;
    applyPath();
    if (pathStatus) pathStatus.textContent = announce ? 'Path cleared.' : '';
  }

  function findPath() {
    if (!pathFrom || !pathTo || !pathStatus || !state.nodes.length) return;
    var from = state.nodeByID[pathFrom.value];
    var to = state.nodeByID[pathTo.value];
    if (!from || !to) {
      pathStatus.textContent = 'Choose two pages.';
      clearPath(false);
      return;
    }
    var path = shortestPath(from.id, to.id);
    if (!path) {
      clearPath(false);
      pathStatus.textContent = 'No link path between ' + from.short + ' and ' + to.short + '.';
      return;
    }
    state.path = path;
    applyPath();
    var route = path.nodes.map(function (n) { return n.short; }).join(' -> ');
    pathStatus.textContent = path.edges.length === 0
      ? 'Same page: ' + from.short + '.'
      : 'Path: ' + path.edges.length + (path.edges.length === 1 ? ' step' : ' steps') +
        ' between ' + from.short + ' and ' + to.short + '. Route: ' + route + '.';
  }

  function updateTagKindOption() {
    var option = kind ? kind.querySelector('option[value="tag"]') : null;
    if (option) option.disabled = !state.showTagHubs;
    if (!state.showTagHubs && kind && kind.value === 'tag') kind.value = 'all';
  }

  // A layout toggle or a scope change rebuilds the visible graph. It clears the
  // selection because the old focus or tag hub may no longer be on the canvas,
  // then runs the same render path as the first load. A popstate passes false
  // so restoring history does not write another entry.
  function relayoutGraph(rebuild, historyMode) {
    clearPath(false);
    state.selected = null;
    state.focus = null;
    state.focusCount = 0;
    state.focusHops = 0;
    state.focusMissing = false;
    state.pendingFocus = null;
    state.tabbable = null;
    state.listAllNodes = false;
    state.listAllEdges = false;
    details.hidden = true;
    details.textContent = '';
    if (rebuild) {
      buildVisibleGraph();
      initTagFilter();
    }
    updateTagKindOption();
    state.anchor = starterPage();
    sizeWorld();
    layoutInitial();
    draw();
    applyFocus();
    simulateThenRender();
    updateListSelection(null);
    if (historyMode !== false) syncURL(historyMode || 'push');
  }

  // The view opens on a page with a typical number of connections rather than
  // the busiest one: a hub's neighbourhood is the densest part of the drawing,
  // which is the opposite of a readable first screen.
  function starterPage() {
    var pages = state.nodes.filter(function (n) { return n.kind === 'page' && !n.stub; });
    if (!pages.length) pages = state.nodes;
    var degrees = pages.map(function (n) { return n.degree; }).sort(function (a, b) { return a - b; });
    var median = degrees[Math.floor(degrees.length / 2)];
    var cap = Math.max(4, median + 2);
    var best = null;
    pages.forEach(function (n) {
      if (n.degree > cap) return;
      if (!best || n.degree > best.degree) best = n;
    });
    return best;
  }

  // A fixed 1000 by 700 world is enough for a small bundle and far too small
  // for a dense one. Giving each node the area its spring length asks for is
  // what stops the layout from saturating against the walls.
  function targetArea(n) {
    // The area per node the circles and names need, including the gaps.
    return n * 110 * 110 / 0.7;
  }

  function sizeWorld() {
    var n = Math.max(1, state.nodes.length);
    W = Math.max(1000, Math.round(Math.sqrt(targetArea(n))));
    H = Math.max(700, Math.round(W * 0.7));
  }

  // The 1st and 99th percentile of a coordinate, so one stranded page cannot
  // decide the scale of the whole drawing.
  function percentileRange(values) {
    var sorted = values.slice().sort(function (a, b) { return a - b; });
    var lo = Math.floor((sorted.length - 1) * 0.01);
    var hi = Math.floor((sorted.length - 1) * 0.99);
    return { min: sorted[lo], max: sorted[hi] };
  }

  // A force layout settles where its springs and repulsion balance, which on a
  // densely linked bundle can be far tighter than the drawing was designed
  // around. Scaling the settled cloud to the area its spring length asks for
  // gives every layout the density its labels and circles expect, without
  // asking the simulation for thousands more ticks.
  function normaliseLayout() {
    if (state.nodes.length < 200 || !state.edges.length) return;
    if (state.clusterSections) return;
    var xr = percentileRange(state.nodes.map(function (n) { return n.x; }));
    var yr = percentileRange(state.nodes.map(function (n) { return n.y; }));
    var minX = xr.min;
    var maxX = xr.max;
    var minY = yr.min;
    var maxY = yr.max;
    var area = (maxX - minX) * (maxY - minY);
    if (!area) return;
    var target = targetArea(state.nodes.length);
    var factor = Math.max(0.25, Math.min(6, Math.sqrt(target / area)));
    if (Math.abs(factor - 1) < 0.05) return;

    var cx = (minX + maxX) / 2;
    var cy = (minY + maxY) / 2;
    state.nodes.forEach(function (n) {
      n.x = cx + (n.x - cx) * factor;
      n.y = cy + (n.y - cy) * factor;
    });

    // The percentiles decide the scale, but a stranded page still has a real
    // position, so the world is sized from the full extent after scaling.
    var realMinX = Infinity;
    var realMinY = Infinity;
    var realMaxX = -Infinity;
    var realMaxY = -Infinity;
    state.nodes.forEach(function (n) {
      realMinX = Math.min(realMinX, n.x);
      realMinY = Math.min(realMinY, n.y);
      realMaxX = Math.max(realMaxX, n.x);
      realMaxY = Math.max(realMaxY, n.y);
    });
    var shiftX = 60 - realMinX;
    var shiftY = 60 - realMinY;
    state.nodes.forEach(function (n) {
      n.x += shiftX;
      n.y += shiftY;
    });
    W = Math.max(W, Math.round(realMaxX - realMinX) + 120);
    H = Math.max(H, Math.round(realMaxY - realMinY) + 120);
  }

  function layoutSeed() {
    var hash = 2166136261;
    function add(text) {
      for (var i = 0; i < text.length; i++) {
        hash ^= text.charCodeAt(i);
        hash = Math.imul(hash, 16777619);
      }
    }
    add(state.clusterSections ? 'sections' : 'force');
    state.nodes.forEach(function (n) {
      add('\x00n');
      add(n.id);
    });
    state.edges.forEach(function (e) {
      add('\x00e');
      add(e.from.id);
      add('\x00');
      add(e.to.id);
      add('\x00');
      add(e.kind);
    });
    return hash >>> 0;
  }

  // mulberry32: small, deterministic and enough for the collision nudge.
  function seededRandom(seed) {
    var value = seed >>> 0;
    return function () {
      value = (value + 0x6D2B79F5) | 0;
      var t = Math.imul(value ^ (value >>> 15), 1 | value);
      t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
      return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
    };
  }

  function seedLayout() {
    layoutRandom = seededRandom(layoutSeed());
  }

  // Placing nodes by index leaves every linked pair at a random distance, so a
  // dense graph spends its whole simulation pulling edges across the world.
  // Walking the catalogue puts each page beside the page that links to it,
  // which leaves the forces a short distance to refine and keeps a
  // neighbourhood compact when it is selected later.
  function layoutInitialWalk() {
    var seen = Object.create(null);
    var queue = [];
    var start = state.anchor || state.nodes[0];
    seen[start.id] = true;
    start.x = W / 2;
    start.y = H / 2;
    start.vx = 0;
    start.vy = 0;
    queue.push(start);

    for (var qi = 0; qi < queue.length; qi++) {
      var current = queue[qi];
      var links = state.adj[current.id] || [];
      var children = [];
      for (var li = 0; li < links.length; li++) {
        var next = links[li].node;
        if (seen[next.id]) continue;
        seen[next.id] = true;
        children.push(next);
      }
      var k = children.length;
      if (!k) continue;
      var base = Math.atan2(current.y - H / 2, current.x - W / 2);
      if (!isFinite(base)) base = qi * 2.399963;
      var radius = 110 + Math.min(20, k) * 10;
      for (var j = 0; j < k; j++) {
        var a = base + (j - (k - 1) / 2) * (Math.PI * 2 / Math.max(6, k)) + (qi % 3) * 0.2;
        var child = children[j];
        child.x = current.x + Math.cos(a) * radius;
        child.y = current.y + Math.sin(a) * radius;
        child.vx = 0;
        child.vy = 0;
        queue.push(child);
      }
    }

    // Pages in a component the walk never reached still need a place to
    // start; the halo around the main cloud is enough for the forces to take
    // over.
    var golden = Math.PI * (3 - Math.sqrt(5));
    var left = state.nodes.filter(function (node) { return !seen[node.id]; });
    left.forEach(function (node, i) {
      var a = i * golden;
      var r = Math.min(W, H) * 0.25 * Math.sqrt((i + 0.5) / Math.max(1, left.length));
      node.x = W / 2 + Math.cos(a) * r;
      node.y = H / 2 + Math.sin(a) * r;
      node.vx = 0;
      node.vy = 0;
    });
  }

  // In section mode the grid is the layout. Each group occupies one cell and
  // its members sit in a small grid inside it, so sections never dissolve into
  // the link cloud. The link edges still show the connections between cells.
  // sliceTreemap gives each group a cell whose area follows its member count.
  // The equal grid a small bundle could afford turned a private tree into 172
  // same-sized cells, where a 1,003-page archive had the same room as a
  // two-page section.
  function sliceTreemap(items, x, y, w, h, out) {
    if (!items.length) return;
    if (items.length === 1) {
      out[items[0].key] = { x: x, y: y, w: w, h: h };
      return;
    }
    var total = 0;
    items.forEach(function (item) { total += item.weight; });
    var half = total / 2;
    var acc = 0;
    var cut = 0;
    for (var i = 0; i < items.length; i++) {
      acc += items[i].weight;
      cut = i + 1;
      if (acc >= half) break;
    }
    if (cut < 1) cut = 1;
    if (cut >= items.length) cut = items.length - 1;
    var first = items.slice(0, cut);
    var rest = items.slice(cut);
    var firstWeight = 0;
    first.forEach(function (item) { firstWeight += item.weight; });
    var ratio = firstWeight / total;
    if (w >= h) {
      sliceTreemap(first, x, y, w * ratio, h, out);
      sliceTreemap(rest, x + w * ratio, y, w * (1 - ratio), h, out);
    } else {
      sliceTreemap(first, x, y, w, h * ratio, out);
      sliceTreemap(rest, x, y + h * ratio, w, h * (1 - ratio), out);
    }
  }

  function layoutInitialClustered() {
    var groups = clusterGroups();
    var names = Object.keys(groups).sort();
    var items = names.map(function (name) {
      return { key: name, weight: Math.max(1, groups[name].length) };
    }).sort(function (a, b) {
      return b.weight - a.weight || a.key.localeCompare(b.key);
    });
    var cells = Object.create(null);
    sliceTreemap(items, 0, 0, W, H, cells);
    state.sectionCells = cells;
    names.forEach(function (name) {
      var cell = cells[name];
      var members = groups[name];
      var innerCols = Math.max(1, Math.min(members.length,
        Math.ceil(Math.sqrt(members.length * (cell.w / cell.h)))));
      var innerRows = Math.ceil(members.length / innerCols);
      var gapX = cell.w / (innerCols + 1);
      var gapY = cell.h / (innerRows + 1);
      members.forEach(function (n, j) {
        n.x = cell.x + gapX * ((j % innerCols) + 1);
        n.y = cell.y + gapY * (Math.floor(j / innerCols) + 1);
        n.vx = 0;
        n.vy = 0;
      });
    });
  }

  // The wiki map arranges its top-level groups as rows and the wikis inside
  // each group as a small grid. A row is taller when it holds more wikis, and
  // the site circle grows with its page count.
  function layoutSiteMap() {
    var groups = state.mapGroups;
    var names = Object.keys(groups).sort(function (a, b) {
      var aa = a ? groupLabel(a) : 'Top level';
      var bb = b ? groupLabel(b) : 'Top level';
      return aa.localeCompare(bb);
    });
    // A phone canvas is taller than it is wide. Let the map use that height
    // instead of letterboxing a landscape world into it.
    var cw = svg.clientWidth || 1000;
    var ch = svg.clientHeight || 700;
    if (cw > 0 && ch > cw) H = Math.max(H, Math.round(W * (ch / cw)));
    var total = Math.max(1, state.nodes.length);
    var narrow = (svg.clientWidth || 1000) < 720;
    var maxCols = narrow ? 3 : 7;
    var cells = Object.create(null);
    var labels = Object.create(null);
    state.sectionCells = cells;
    state.clusterLabels = labels;
    var y = 0;
    names.forEach(function (key) {
      var members = groups[key].slice().sort(function (a, b) {
        return a.title.localeCompare(b.title);
      });
      var h = H * members.length / total;
      var cell = { x: 0, y: y, w: W, h: h };
      cells[key] = cell;
      labels[key] = key ? groupLabel(key) : 'Top level';
      var cols = Math.max(1, Math.min(members.length,
        Math.round(Math.sqrt(members.length * (W / Math.max(1, h))))));
      cols = Math.min(cols, maxCols);
      var rows = Math.ceil(members.length / cols);
      // Leave the top of a group row for its label. The names are drawn at a
      // fixed screen size, so a narrow canvas needs the room more than a wide
      // one does.
      var padTop = Math.min(70, h * 0.2);
      var innerH = Math.max(1, h - padTop - 8);
      members.forEach(function (n, j) {
        n.x = cell.x + cell.w * ((j % cols) + 0.5) / cols;
        n.y = cell.y + padTop + innerH * (Math.floor(j / cols) + 0.5) / rows;
        n.vx = 0;
        n.vy = 0;
      });
      y += h;
    });
  }

  function layoutInitial() {
    seedLayout();
    if (state.siteMap) {
      layoutSiteMap();
    } else if (state.clusterSections) {
      layoutInitialClustered();
    } else {
      layoutInitialWalk();
    }
  }

  function pageSectionKey(n) {
    var site = n.siteKey || n.site;
    var id = n.sectionID || (state.legacySections ? (n.section || 'Overview') : '\x00root');
    return (site ? site + '\x00' : '') + id;
  }

  function clusterGroups() {
    var groups = Object.create(null);
    var labels = Object.create(null);
    state.nodes.forEach(function (n) {
      if (n.kind === 'page' && !n.stub) {
        var key = pageSectionKey(n);
        labels[key] = n.section || 'Overview';
        (groups[key] || (groups[key] = [])).push(n);
      }
    });
    var tags = state.nodes.filter(function (n) { return n.kind === 'tag'; });
    if (tags.length) {
      groups['\x00tag-hubs'] = tags;
      labels['\x00tag-hubs'] = 'Tag hubs';
    }
    var stubs = state.nodes.filter(function (n) { return n.kind === 'page' && n.stub; });
    if (stubs.length) {
      groups['\x00missing-pages'] = stubs;
      labels['\x00missing-pages'] = 'Missing pages';
    }

    // Distinct sections can share a display title, and synthetic cells can
    // share one with a real section. Keep the cells separate and say which is
    // which when the label alone would be ambiguous.
    var counts = Object.create(null);
    Object.keys(labels).forEach(function (key) {
      counts[labels[key]] = (counts[labels[key]] || 0) + 1;
    });
    Object.keys(labels).forEach(function (key) {
      if (counts[labels[key]] < 2) return;
      if (key.indexOf('\x00root') !== -1) {
        var root = groups[key][0];
        var rootSite = root && (root.siteKey || root.site);
        labels[key] += rootSite ? ' (' + rootSite + ')' : ' (root)';
      } else if (key.indexOf('\x00tag-hubs') !== -1) {
        labels[key] += ' (all tags)';
      } else if (key.indexOf('\x00missing-pages') !== -1) {
        labels[key] += ' (broken links)';
      } else {
        var first = groups[key][0];
        var suffix = first
          ? [first.siteKey || first.site, first.sectionID].filter(Boolean).join(' / ')
          : key;
        labels[key] += ' (' + (suffix || key) + ')';
      }
    });
    state.clusterLabels = labels;
    return groups;
  }

  function clampToSectionCell(n) {
    if (!state.clusterSections || !state.sectionCells) return;
    var key = n.kind === 'tag' ? '\x00tag-hubs' : n.stub ? '\x00missing-pages' : pageSectionKey(n);
    var cell = state.sectionCells[key];
    if (!cell) return;
    var pad = Math.min(24, Math.max(10, Math.min(cell.w, cell.h) * 0.08));
    n.x = Math.max(cell.x + pad, Math.min(cell.x + cell.w - pad, n.x));
    n.y = Math.max(cell.y + pad, Math.min(cell.y + cell.h - pad, n.y));
  }

  function renderSections() {
    if (!sectionLayer) return;
    sectionLayer.textContent = '';
    if ((!state.clusterSections && !state.siteMap) || !state.sectionCells) return;
    Object.keys(state.sectionCells).sort().forEach(function (name) {
      var cell = state.sectionCells[name];
      var label = document.createElementNS(NS, 'text');
      label.setAttribute('class', 'graph-section-label');
      var box = document.createElementNS(NS, 'rect');
      box.setAttribute('class', 'graph-section-box');
      box.setAttribute('vector-effect', 'non-scaling-stroke');
      box.setAttribute('x', (cell.x + 6).toFixed(2));
      box.setAttribute('y', (cell.y + 6).toFixed(2));
      box.setAttribute('width', Math.max(0, cell.w - 12).toFixed(2));
      box.setAttribute('height', Math.max(0, cell.h - 12).toFixed(2));
      sectionLayer.appendChild(box);
      label.setAttribute('x', cell.x.toFixed(2));
      label.setAttribute('y', cell.y.toFixed(2));
      label.setAttribute('text-anchor', 'start');
      label.setAttribute('dominant-baseline', 'hanging');
      label.setAttribute('data-section', name);
      label.setAttribute('aria-hidden', 'true');
      label.textContent = state.clusterLabels[name] || name;
      sectionLayer.appendChild(label);
    });
    sizeSectionLabels();
  }

  // A zoom gesture changes the label font on every wheel step. Measuring each
  // name on each step is what makes a large section grid drop frames, so the
  // exact fit waits for the gesture to stop. zoomSettlesAt is the moment the
  // last step is old enough to be over.
  var zoomSettlesAt = 0;
  var mapResizeTimer = 0;
  var sectionFitTimer = 0;

  function sizeSectionLabels() {
    if (!sectionLayer) return;
    var scale = state.scale || 1;
    var pad = 6 / scale;
    var font = 12 / scale;
    Array.prototype.forEach.call(sectionLayer.querySelectorAll('.graph-section-label'), function (label) {
      var key = label.getAttribute('data-section');
      var cell = state.sectionCells && state.sectionCells[key];
      if (!cell) return;
      label.style.fontSize = font + 'px';
      label.setAttribute('x', (cell.x + pad).toFixed(2));
      label.setAttribute('y', (cell.y + pad).toFixed(2));
    });
    if (sectionFitTimer) {
      window.clearTimeout(sectionFitTimer);
      sectionFitTimer = 0;
    }
    var wait = zoomSettlesAt - Date.now();
    if (wait > 0) {
      sectionFitTimer = window.setTimeout(sizeSectionLabels, wait + 10);
      return;
    }
    fitSectionLabels(font, pad);
  }

  function fitSectionLabels(font, pad) {
    Array.prototype.forEach.call(sectionLayer.querySelectorAll('.graph-section-label'), function (label) {
      var key = label.getAttribute('data-section');
      var cell = state.sectionCells && state.sectionCells[key];
      if (!cell) return;
      fitSectionLabel(label, state.clusterLabels[key] || key, font, Math.max(18, cell.w - pad * 2));
    });
  }

  // A section name that does not fit its cell is shortened with an ellipsis,
  // not squeezed. Compressing the glyphs keeps every character and loses the
  // shapes that make the name readable, and the result spills into the next
  // cell at a narrow width. The fit is cached by font size and width, because
  // only those change the room a name has.
  function fitSectionLabel(label, full, font, available) {
    var key = font.toFixed(2) + '/' + available.toFixed(1);
    if (label.getAttribute('data-fit') === key) return;
    label.setAttribute('data-fit', key);
    label.textContent = full;
    if (label.getComputedTextLength() <= available) return;
    var low = 0;
    var high = full.length;
    while (low < high) {
      var mid = Math.ceil((low + high) / 2);
      label.textContent = full.slice(0, mid) + '\u2026';
      if (label.getComputedTextLength() <= available) low = mid;
      else high = mid - 1;
    }
    var cut = low;
    var space = full.lastIndexOf(' ', cut);
    if (space > 0) cut = space;
    label.textContent = full.slice(0, cut).replace(/\s+$/, '') + '\u2026';
  }

  // A webfont that swaps in after first paint changes every measurement. The
  // node labels already forget their widths for that reason; the section fit
  // is cached by size, so it has to forget too.
  function refitSectionLabels() {
    if (!sectionLayer) return;
    Array.prototype.forEach.call(sectionLayer.querySelectorAll('.graph-section-label'), function (label) {
      label.removeAttribute('data-fit');
    });
    sizeSectionLabels();
  }

  function tick() {
    repel();
    springs();
    centre();
    integrate();
  }

  function repel() {
    var nodes = state.nodes;
    var n = nodes.length;

    function pair(a, b) {
      var dx = a.x - b.x;
      var dy = a.y - b.y;
      var d2 = dx * dx + dy * dy;
      if (d2 < 1) {
        state.layoutNudges += 1;
        dx = layoutRandom() - 0.5;
        dy = layoutRandom() - 0.5;
        d2 = dx * dx + dy * dy + 0.01;
      }
      if (d2 > 320 * 320) return;
      var d = Math.sqrt(d2);
      var force = Math.min(14, 3000 / d2);
      var fx = (dx / d) * force;
      var fy = (dy / d) * force;
      a.vx += fx;
      a.vy += fy;
      b.vx -= fx;
      b.vy -= fy;
    }

    if (n <= 300) {
      for (var i = 0; i < n; i++) {
        for (var j = i + 1; j < n; j++) pair(nodes[i], nodes[j]);
      }
      return;
    }

    var cell = 180;
    var grid = Object.create(null);
    for (var k = 0; k < n; k++) {
      var node = nodes[k];
      var key = Math.floor(node.x / cell) + ',' + Math.floor(node.y / cell);
      (grid[key] || (grid[key] = [])).push(k);
    }
    for (var a = 0; a < n; a++) {
      var current = nodes[a];
      var cx = Math.floor(current.x / cell);
      var cy = Math.floor(current.y / cell);
      for (var gx = cx - 1; gx <= cx + 1; gx++) {
        for (var gy = cy - 1; gy <= cy + 1; gy++) {
          var bucket = grid[gx + ',' + gy];
          if (!bucket) continue;
          for (var b = 0; b < bucket.length; b++) {
            var other = bucket[b];
            if (other <= a) continue;
            pair(current, nodes[other]);
          }
        }
      }
    }
  }

  function springs() {
    state.edges.forEach(function (e) {
      var dx = e.to.x - e.from.x;
      var dy = e.to.y - e.from.y;
      var d = Math.sqrt(dx * dx + dy * dy) || 0.01;
      var target = e.kind === 'tag' ? 70 : 110;
      var force = (d - target) * 0.02;
      var fx = (dx / d) * force;
      var fy = (dy / d) * force;
      e.from.vx += fx;
      e.from.vy += fy;
      e.to.vx -= fx;
      e.to.vy -= fy;
    });
  }

  function centre() {
    state.nodes.forEach(function (n) {
      n.vx += (W / 2 - n.x) * 0.0018;
      n.vy += (H / 2 - n.y) * 0.0018;
    });
  }

  function integrate() {
    state.nodes.forEach(function (n) {
      if (n.fixed) {
        n.vx = 0;
        n.vy = 0;
        return;
      }
      n.vx *= 0.8;
      n.vy *= 0.8;
      // A stiff spring on a long edge can overshoot by hundreds of units in
      // one tick, and a hub with many edges can oscillate forever. Capping the
      // step keeps the cloud settling instead of sloshing.
      var speed = Math.sqrt(n.vx * n.vx + n.vy * n.vy);
      if (speed > 12) {
        n.vx *= 12 / speed;
        n.vy *= 12 / speed;
      }
      n.x += n.vx;
      n.y += n.vy;
      if (n.x < 20) { n.x = 20; n.vx *= -0.4; }
      if (n.x > W - 20) { n.x = W - 20; n.vx *= -0.4; }
      if (n.y < 20) { n.y = 20; n.vy *= -0.4; }
      if (n.y > H - 20) { n.y = H - 20; n.vy *= -0.4; }
      clampToSectionCell(n);
    });
  }

  function clusterKeyOf(n) {
    if (n.kind === 'tag') return '\x00tag-hubs';
    if (n.stub) return '\x00missing-pages';
    return pageSectionKey(n);
  }

  // A section view at overview scale shows the traffic between cells, not every
  // thread inside them. The individual edges stay in the DOM for the zoomed-in
  // view and for a focus, where the reader is asking about one page.
  function renderCellEdges() {
    state.cellEdgeCount = 0;
    if (state.siteMap || !state.clusterSections || !state.sectionCells) return;
    var pairs = Object.create(null);
    state.edges.forEach(function (e) {
      var from = clusterKeyOf(e.from);
      var to = clusterKeyOf(e.to);
      if (!from || !to || from === to) return;
      var key = from < to ? from + '\x00' + to : to + '\x00' + from;
      if (!pairs[key]) pairs[key] = { from: from, to: to, count: 0 };
      pairs[key].count += 1;
    });
    Object.keys(pairs).forEach(function (key) {
      var pair = pairs[key];
      var a = state.sectionCells[pair.from];
      var b = state.sectionCells[pair.to];
      if (!a || !b) return;
      var line = document.createElementNS(NS, 'line');
      line.setAttribute('class', 'graph-cell-edge');
      line.setAttribute('x1', (a.x + a.w / 2).toFixed(2));
      line.setAttribute('y1', (a.y + a.h / 2).toFixed(2));
      line.setAttribute('x2', (b.x + b.w / 2).toFixed(2));
      line.setAttribute('y2', (b.y + b.h / 2).toFixed(2));
      line.setAttribute('stroke-width', String(1 + Math.min(4, Math.sqrt(pair.count))));
      var title = document.createElementNS(NS, 'title');
      var fromLabel = state.clusterLabels[pair.from] || pair.from;
      var toLabel = state.clusterLabels[pair.to] || pair.to;
      title.textContent = countText(pair.count, 'link', 'links') + ' between ' + fromLabel + ' and ' + toLabel;
      line.appendChild(title);
      edgeLayer.appendChild(line);
      state.cellEdgeCount += 1;
    });
  }

  function draw() {
    sectionLayer.textContent = '';
    edgeLayer.textContent = '';
    nodeLayer.textContent = '';
    state.edgeElements = [];
    renderCellEdges();

    state.edges.forEach(function (e) {
      var line = document.createElementNS(NS, 'line');
      var cross = e.from.siteKey && e.to.siteKey && e.from.siteKey !== e.to.siteKey;
      line.setAttribute('class', 'graph-edge ' + e.kind + (cross ? ' cross-site' : ''));
      line.setAttribute('vector-effect', 'non-scaling-stroke');
      if (e.count) line.setAttribute('stroke-width', String(1 + Math.min(4, Math.sqrt(e.count))));
      edgeLayer.appendChild(line);
      state.edgeElements.push({ el: line, edge: e });
    });

    state.nodes.forEach(function (n) {
      var g = document.createElementNS(NS, 'g');
      var trustClass = '';
      if (n.kind === 'page' && !n.stub) {
        if (n.drifted || n.stale) trustClass = ' trust-stale';
        else if (n.trust === 'human-reviewed') trustClass = ' trust-human';
        else if (n.trust === 'machine-confirmed') trustClass = ' trust-machine';
        else trustClass = ' trust-unverified';
        if (n.status === 'draft') trustClass += ' status-draft';
      }
      g.setAttribute('class', 'graph-node-group ' + n.kind + (n.stub ? ' stub' : '') + trustClass);
      g.setAttribute('data-id', n.id);
      if (n.short !== n.title) {
        var full = document.createElementNS(NS, 'title');
        full.textContent = n.title;
        g.appendChild(full);
      }

      var r = nodeRadius(n);
      var circle = document.createElementNS(NS, 'circle');
      circle.setAttribute('r', String(r));
      circle.setAttribute('tabindex', n.index === 0 ? '0' : '-1');
      circle.setAttribute('role', 'button');
      circle.setAttribute('aria-label', ariaLabel(n));
      circle.addEventListener('focus', function () { setTabbable(n); });
      circle.addEventListener('click', function (ev) {
        ev.stopPropagation();
        if (swallowClick) {
          swallowClick = false;
          return;
        }
        select(n, true);
      });
      circle.addEventListener('keydown', function (ev) {
        if (ev.key === 'Enter' || ev.key === ' ') {
          ev.preventDefault();
          select(n, true);
          return;
        }
        if (ev.key === 'ArrowRight' || ev.key === 'ArrowDown') {
          ev.preventDefault();
          focusStep(n, 1);
          return;
        }
        if (ev.key === 'ArrowLeft' || ev.key === 'ArrowUp') {
          ev.preventDefault();
          focusStep(n, -1);
          return;
        }
        if (ev.key === 'Home' || ev.key === 'End') {
          ev.preventDefault();
          focusEdge(ev.key === 'End');
        }
      });
      circle.addEventListener('pointerdown', function (ev) { startDrag(ev, n); });
      g.appendChild(circle);

      var label = document.createElementNS(NS, 'text');
      label.setAttribute('class', 'graph-label');
      label.setAttribute('text-anchor', 'middle');
      label.setAttribute('aria-hidden', 'true');
      label.setAttribute('y', String(-r - 5));
      label.textContent = labelText(n.short);
      g.appendChild(label);
      n.label = label;

      nodeLayer.appendChild(g);
      n.el = g;
      n.circle = circle;
    });

    renderPositions();
    applyLabels();
    applyPath();
  }

  function renderPositions(withEdges) {
    state.nodes.forEach(function (n) {
      if (n.el) {
        n.el.setAttribute('transform', 'translate(' + n.x.toFixed(2) + ',' + n.y.toFixed(2) + ')');
      }
    });
    if (withEdges === false) return;
    state.edgeElements.forEach(function (item) {
      var e = item.edge;
      item.el.setAttribute('x1', e.from.x.toFixed(2));
      item.el.setAttribute('y1', e.from.y.toFixed(2));
      item.el.setAttribute('x2', e.to.x.toFixed(2));
      item.el.setAttribute('y2', e.to.y.toFixed(2));
    });
  }

  function simulateThenRender() {
    var n = state.nodes.length;
    var generation = ++state.layoutGeneration;
    state.layoutNudges = 0;
    app.setAttribute('data-layout', 'running');

    function finishLayout() {
      if (generation !== state.layoutGeneration) return;
      app.setAttribute('data-layout-nudges', String(state.layoutNudges));
      app.setAttribute('data-layout', 'ready');
    }

    if (state.siteMap) {
      state.totalTicks = 0;
      state.step = 0;
      initialView();
      renderPositions();
      renderSections();
      applyFilter();
      placeLabels();
      applyPendingFocus();
      finishLayout();
      return;
    }
    if (state.clusterSections) {
      state.totalTicks = 0;
      state.step = 0;
      normaliseLayout();
      initialView();
      renderPositions();
      renderSections();
      applyFilter();
      placeLabels();
      applyPendingFocus();
      finishLayout();
      return;
    }
    // A larger world needs fewer ticks than a cramped one, because the walk
    // already starts near the density the springs ask for.
    state.totalTicks = n > 1200 ? 300 : n > 600 ? 280 : n > 300 ? 260 : 320;
    state.step = 0;

    if (n <= 250) {
      for (; state.step < state.totalTicks; state.step++) tick();
      normaliseLayout();
      initialView();
      renderPositions();
      renderSections();
      applyFilter();
      applyPendingFocus();
      finishLayout();
      return;
    }

    setStatus('Laying out ' + n + ' nodes...');
    var paint = 0;
    function frame() {
      if (generation !== state.layoutGeneration) return;
      var end = Math.min(state.step + 4, state.totalTicks);
      for (; state.step < end; state.step++) tick();
      var done = state.step >= state.totalTicks;
      paint += 1;
      // Node and edge coordinates are most of the DOM work and cannot be read
      // while the cloud is still moving, so a dense layout writes them every
      // few frames and draws the edges once, at the end.
      if (done || n <= 1200 || paint % 4 === 0) renderPositions(done || n <= 600);
      if (!done) {
        requestAnimationFrame(frame);
        return;
      }
      normaliseLayout();
      initialView();
      renderPositions();
      renderSections();
      applyFilter();
      applyPendingFocus();
      finishLayout();
    }
    requestAnimationFrame(frame);
  }

  function applyPendingFocus() {
    if (!state.pendingFocus) return;
    var pending = state.pendingFocus;
    state.pendingFocus = null;
    select(pending.node, true, pending.hops, true);
    syncURL('replace');
  }

  function updateEdgeVisibility() {
    app.classList.toggle('hide-edges', !state.focus && 11 * state.scale < EDGE_MIN_TEXT_PX);
    app.classList.toggle('show-cell-edges',
      state.clusterSections && !state.siteMap && !state.focus && !state.path &&
      state.nodes.length >= 120 && state.cellEdgeCount > 0 &&
      state.scale < CELL_EDGE_SCALE);
  }

  function applyView() {
    svg.setAttribute('viewBox', state.view.x + ' ' + state.view.y + ' ' + state.view.w + ' ' + state.view.h);
    var cw = svg.clientWidth || 1000;
    var ch = svg.clientHeight || 700;
    state.scale = Math.min(cw / state.view.w, ch / state.view.h) || 1;
    updateEdgeVisibility();
    sizeSectionLabels();
    scheduleLabels();
    updateStatus();
  }

  // A dense graph opens on a readable patch around a typical page, not on the
  // whole cloud: at this scale the circles separate and names fit. Fit view
  // remains the map, and selecting a node reframes its neighbourhood.
  function initialView() {
    if (!state.nodes.length) {
      fitView();
      return;
    }
    fitView();
    if (state.clusterSections) return;
    if (!state.anchor) return;
    // A fit that would draw the edges as specks is not a useful first screen,
    // whether the catalogue is large or the canvas is narrow.
    if (state.nodes.length <= LOCAL_VIEW_NODES && 11 * state.scale >= EDGE_MIN_TEXT_PX) return;
    var cw = svg.clientWidth || 1000;
    var ch = svg.clientHeight || 700;
    centerOn(state.anchor, cw / READABLE_SCALE, ch / READABLE_SCALE);
  }

  function centerOn(n, w, h) {
    var x = n.x - w / 2;
    var y = n.y - h / 2;
    x = W > w ? Math.max(0, Math.min(W - w, x)) : (W - w) / 2;
    y = H > h ? Math.max(0, Math.min(H - h, y)) : (H - h) / 2;
    state.overview = false;
    state.view = { x: x, y: y, w: w, h: h };
    applyView();
    updateStatus();
  }

  function fitView() {
    state.overview = true;
    if (!state.nodes.length) {
      state.view = { x: 0, y: 0, w: W, h: H };
      applyView();
      return;
    }
    var minX = Infinity;
    var minY = Infinity;
    var maxX = -Infinity;
    var maxY = -Infinity;
    if (state.nodes.length > 200) {
      // An overview should not let one stranded page decide the scale, so the
      // edges of the bounding box are trimmed to the first and last percent.
      var xr = percentileRange(state.nodes.map(function (n) { return n.x; }));
      var yr = percentileRange(state.nodes.map(function (n) { return n.y; }));
      minX = xr.min;
      maxX = xr.max;
      minY = yr.min;
      maxY = yr.max;
      var pad = 80;
      minX -= pad;
      minY -= pad;
      maxX += pad;
      maxY += pad;
    } else {
      state.nodes.forEach(function (n) {
        var r = nodeRadius(n) + 28;
        minX = Math.min(minX, n.x - r);
        minY = Math.min(minY, n.y - r);
        maxX = Math.max(maxX, n.x + r);
        maxY = Math.max(maxY, n.y + r);
      });
      minX -= 20;
      minY -= 20;
      maxX += 20;
      maxY += 20;
    }
    if (state.clusterSections && state.sectionCells) {
      Object.keys(state.sectionCells).forEach(function (name) {
        var cell = state.sectionCells[name];
        minX = Math.min(minX, cell.x);
        minY = Math.min(minY, cell.y);
        maxX = Math.max(maxX, cell.x + cell.w);
        maxY = Math.max(maxY, cell.y + cell.h);
      });
    }
    state.view = {
      x: minX,
      y: minY,
      w: Math.max(240, maxX - minX),
      h: Math.max(180, maxY - minY)
    };
    applyView();
    updateStatus();
  }

  // The padded extent of a set of nodes, in world units.
  function boundsOf(ids) {
    var minX = Infinity;
    var minY = Infinity;
    var maxX = -Infinity;
    var maxY = -Infinity;
    state.nodes.forEach(function (n) {
      if (ids[n.id] == null) return;
      var r = nodeRadius(n) + 30;
      minX = Math.min(minX, n.x - r);
      minY = Math.min(minY, n.y - r);
      maxX = Math.max(maxX, n.x + r);
      maxY = Math.max(maxY, n.y + r);
    });
    return {
      minX: minX,
      minY: minY,
      maxX: maxX,
      maxY: maxY,
      w: maxX - minX,
      h: maxY - minY
    };
  }

  // Fit the view to one neighbourhood, keeping the canvas aspect so the text
  // is not scaled down by letterboxing.
  function fitBounds(ids) {
    var b = boundsOf(ids);
    if (b.minX === Infinity) return;
    var w = Math.max(320, b.w);
    var h = Math.max(240, b.h);
    var cw = svg.clientWidth || 1000;
    var ch = svg.clientHeight || 700;
    if (w / h < cw / ch) w = h * cw / ch;
    else h = w * ch / cw;
    state.overview = false;
    state.view = {
      x: (b.minX + b.maxX) / 2 - w / 2,
      y: (b.minY + b.maxY) / 2 - h / 2,
      w: w,
      h: h
    };
    applyView();
  }

  function matches(n) {
    if (state.siteMap) {
      var mapQuery = state.query;
      if (!mapQuery) return true;
      var mapHay = (n.title + ' ' + n.siteKey + ' ' + n.groupLabel).toLowerCase();
      return mapHay.indexOf(mapQuery) !== -1;
    }
    if (kind.value === 'page' && (n.kind !== 'page' || n.stub)) return false;
    if (kind.value === 'tag' && n.kind !== 'tag') return false;
    if (kind.value === 'stub' && !n.stub) return false;
    if (state.selectedTags.length) {
      if (n.kind === 'tag') {
        if (state.selectedTags.indexOf(tagSlugOfNode(n)) === -1) return false;
      } else {
        for (var t = 0; t < state.selectedTags.length; t++) {
          if (n.tagSlugs.indexOf(state.selectedTags[t]) === -1) return false;
        }
      }
    }
    var q = state.query;
    if (!q) return true;
    var hay = (n.title + ' ' + n.id + ' ' + n.section + ' ' + n.type + ' ' +
      n.tags.join(' ') + ' ' + n.site).toLowerCase();
    return hay.indexOf(q) !== -1;
  }

  function applyFilter() {
    state.query = filter.value.trim().toLowerCase();
    state.nodes.forEach(function (n) {
      n.matched = matches(n);
      if (n.el) n.el.classList.toggle('is-dim', !n.matched);
    });
    state.edgeElements.forEach(function (item) {
      item.el.classList.toggle('is-dim', !(item.edge.from.matched && item.edge.to.matched));
    });
    scheduleLabels();
    ensureTabbable();
    updateStatus();
    renderList();
  }

  function updateStatus() {
    var total = state.nodes.length;
    var shown = 0;
    state.nodes.forEach(function (n) { if (n.matched) shown += 1; });
    var noun = total === 1 ? 'node' : 'nodes';
    if (state.siteMap) {
      var wikis = total === 1 ? 'wiki' : 'wikis';
      var mapText = shown === total
        ? formatCount(total) + ' ' + wikis + '.'
        : 'Showing ' + formatCount(shown) + ' of ' + formatCount(total) + ' ' + wikis + '.';
      mapText += ' Select a wiki to open its graph.';
      if (state.siteMissing) mapText += ' Wiki not found; showing the wiki map.';
      if (state.focusMissing) mapText += ' Focus node not found; showing the wiki map.';
      setStatus(mapText);
      var mapDesc = document.getElementById('graphDesc');
      if (mapDesc) mapDesc.textContent = 'Wikis as nodes. ' + mapText +
        ' Use the arrow keys to move between wikis and Enter to open one.';
      return;
    }
    var prefix = state.site ? state.siteTitle + ': ' : (isTreeCatalogue() ? 'All wikis: ' : '');
    var text = prefix + (shown === total
      ? formatCount(total) + ' ' + noun + '.'
      : 'Showing ' + formatCount(shown) + ' of ' + formatCount(total) + ' ' + noun + '.');
    if (state.logHidden) {
      text += ' ' + formatCount(state.logHidden) + ' log entries hidden.';
    }
    if (!state.showTagHubs && state.scopeNodes.some(function (n) { return n.kind === 'tag'; })) {
      text += ' Tag hubs hidden.';
    }
    if (state.siteMissing) text += ' Wiki not found; showing all wikis.';
    if (state.typeMissing) text += ' Type not found; showing the default.';
    if (state.focus && state.selected) {
      text += ' Focused on ' + state.selected.short + ': ' + formatCount(state.focusCount) +
        (state.focusCount === 1 ? ' node' : ' nodes') + ' within ' +
        state.focusHops + (state.focusHops === 1 ? ' hop' : ' hops') + '. Press Escape to clear.';
    } else if (state.focusMissing) {
      text += ' Focus node not found; showing the default view.';
    } else if (state.overview && total > LOCAL_VIEW_NODES) {
      text += ' Overview zoom. Select a node or zoom in for its neighbourhood.';
    } else {
      text += coarsePointer()
        ? ' Pinch to zoom, drag to pan.'
        : ' Scroll to zoom, drag the background to pan.';
    }
    if (labels.checked && !pagesMayLabel() && hasOrdinaryPages()) {
      text += ' Labels show hubs; zoom in for page names.';
    }
    var missing = state.selectedTags.filter(function (slug) {
      return !state.tagBySlug[slug];
    });
    if (missing.length) {
      text += ' Not in this graph: ' + missing.map(tagLabel).join(', ') + '.';
    }
    setStatus(text);
    syncLogToggle();
    var desc = document.getElementById('graphDesc');
    if (desc) desc.textContent = 'Pages and tags as nodes. ' + text +
      ' Use the arrow keys to move between nodes and Enter for details.';
  }

  function applyLabels() {
    app.classList.toggle('hide-labels', !labels.checked);
    placeLabels();
  }

  function scheduleLabels() {
    if (state.labelFrame) return;
    state.labelFrame = requestAnimationFrame(function () {
      state.labelFrame = 0;
      placeLabels();
    });
  }

  // An edge whose endpoints are both off-screen cannot be read, and a dense
  // graph has thousands of them crossing a local view. An edge that leaves
  // the view is kept, so the connection to what is outside stays visible.
  function cullEdges() {
    var scale = state.scale || 1;
    var view = state.view;
    var last = state.cullView;
    if (last && Math.abs(view.x - last.x) < 40 && Math.abs(view.y - last.y) < 40 &&
        Math.abs(view.w - last.w) < 1 && Math.abs(view.h - last.h) < 1 &&
        Math.abs(scale - last.scale) < 0.01) return;
    state.cullView = { x: view.x, y: view.y, w: view.w, h: view.h, scale: scale };
    var margin = 30 / scale;
    var x0 = view.x - margin;
    var x1 = view.x + view.w + margin;
    var y0 = view.y - margin;
    var y1 = view.y + view.h + margin;
    state.edgeElements.forEach(function (item) {
      var e = item.edge;
      var fromIn = e.from.x >= x0 && e.from.x <= x1 && e.from.y >= y0 && e.from.y <= y1;
      var toIn = e.to.x >= x0 && e.to.x <= x1 && e.to.y >= y0 && e.to.y <= y1;
      item.el.classList.toggle('is-culled', !fromIn && !toIn);
    });
  }

  function isLabelHub(n) {
    return n.kind === 'site' || n.kind === 'tag' || !!state.hubIDs[n.id];
  }

  function labelTier(n) {
    if (n === state.selected) return 0;
    return isLabelHub(n) ? 1 : 2;
  }

  // A focus, a filter or a zoomed-in view is a request for page names. The
  // map itself stays at hubs.
  function pagesMayLabel() {
    return state.siteMap || state.scale >= PAGE_LABEL_SCALE || !!state.focus || !!state.query ||
      (kind && kind.value !== 'all') || state.selectedTags.length > 0;
  }

  function hasOrdinaryPages() {
    for (var i = 0; i < state.nodes.length; i++) {
      if (labelTier(state.nodes[i]) === 2) return true;
    }
    return false;
  }

  // Labels are placed greedily, the busiest nodes and the selection first. A
  // name is drawn only when it fits without covering another name or another
  // node, and both tests use the drawn text rather than a character count. A
  // dense view therefore shows fewer names, and the node still reveals its
  // own on hover or selection. The names keep their screen size at every zoom.
  function placeLabels() {
    cullEdges();
    var scale = state.scale || 1;
    var fontWorld = 11 / scale;
    var relayout = state.labelScale !== scale;
    state.labelScale = scale;
    var order = state.nodes.slice().sort(function (a, b) {
      return labelTier(a) - labelTier(b) || b.degree - a.degree ||
        a.title.localeCompare(b.title);
    });
    order.forEach(function (n) {
      var label = n.label;
      if (!label) return;
      label.setAttribute('data-tier', String(labelTier(n)));
      label.classList.add('is-colliding');
      if (relayout) {
        label.style.fontSize = fontWorld + 'px';
        label.setAttribute('y', String(-(nodeRadius(n) + 4 / scale + fontWorld * 0.2)));
      }
    });
    if ((!labels.checked && !state.siteMap) || !state.nodes.length) return;

    var grid = circleGrid();
    var boxes = [];
    // A section label owns the top strip of its cell. Reserving that strip
    // keeps a page name from being drawn under it, including before a webfont
    // has settled and its measured width would still be the fallback's.
    if (state.sectionCells && (state.clusterSections || state.siteMap)) {
      Object.keys(state.sectionCells).forEach(function (key) {
        var cell = state.sectionCells[key];
        boxes.push({ x: cell.x, y: cell.y, w: cell.w, h: (12 / scale) * 2 });
      });
    }
    if (sectionLayer) {
      Array.prototype.forEach.call(sectionLayer.querySelectorAll('.graph-section-label'), function (label) {
        var box = label.getBBox();
        if (!box.width || !box.height) return;
        boxes.push({ x: box.x - 2, y: box.y - 2, w: box.width + 4, h: box.height + 4 });
      });
    }
    var placed = 0;
    for (var i = 0; i < order.length && placed < LABEL_LIMIT; i++) {
      var n = order[i];
      if (!n.matched) continue;
      if (labelTier(n) === 2 && !pagesMayLabel()) continue;
      if (state.focus && state.focus[n.id] == null &&
          !(state.path && state.path.nodes.indexOf(n) !== -1)) continue;
      var view = state.view;
      var margin = 40 / scale;
      if (n.x < view.x - margin || n.x > view.x + view.w + margin ||
          n.y < view.y - margin || n.y > view.y + view.h + margin) continue;
      var label = n.label;
      if (!label) continue;
      var text = label.textContent || '';
      var w = labelWidth(label, text) / scale;
      if (!w) continue;
      var r = nodeRadius(n);
      var gap = 4 / scale;
      var boxH = fontWorld;
      var rect = {
        x: n.x - w / 2 - 1,
        y: n.y - r - gap - boxH,
        w: w + 2,
        h: boxH + 1
      };
      var chosen = n === state.selected;
      if (!chosen && coversCircle(grid, rect, n)) continue;
      if (!chosen && coversBox(boxes, rect)) continue;
      boxes.push(rect);
      placed += 1;
      label.classList.remove('is-colliding');
    }
  }

  var measureCanvas = null;

  function labelWidth(label, text) {
    if (state.widths[text]) return state.widths[text];
    var w = 0;
    if (!measureCanvas) measureCanvas = document.createElement('canvas');
    var ctx = measureCanvas.getContext && measureCanvas.getContext('2d');
    if (ctx) {
      var cs = window.getComputedStyle(label);
      try {
        // Always measure at the screen size the name is drawn at; the world
        // width then follows from the zoom.
        ctx.font = '11px ' + (cs.fontFamily || 'sans-serif');
        w = ctx.measureText(text).width;
      } catch (e) {
        w = 0;
      }
    }
    if (!w) w = text.length * 5.6;
    state.widths[text] = w;
    return w;
  }

  function circleGrid() {
    var cell = 64;
    var cells = Object.create(null);
    state.nodes.forEach(function (n) {
      var key = Math.floor(n.x / cell) + ',' + Math.floor(n.y / cell);
      (cells[key] || (cells[key] = [])).push(n);
    });
    return { cell: cell, cells: cells };
  }

  // The label's own node is skipped: the name sits above it by design, and
  // once a zoom shrinks the gap below the padding, testing it would drop the
  // name of every node at full zoom.
  function coversCircle(grid, rect, self) {
    var cell = grid.cell;
    var x0 = Math.floor(rect.x / cell);
    var x1 = Math.floor((rect.x + rect.w) / cell);
    var y0 = Math.floor(rect.y / cell);
    var y1 = Math.floor((rect.y + rect.h) / cell);
    for (var gx = x0; gx <= x1; gx++) {
      for (var gy = y0; gy <= y1; gy++) {
        var bucket = grid.cells[gx + ',' + gy];
        if (!bucket) continue;
        for (var i = 0; i < bucket.length; i++) {
          var n = bucket[i];
          if (n === self) continue;
          // A faded node is context, not an obstacle: names of the focus set
          // or of a filter's matches may sit over the pages it hides.
          if (n.el && n.el.classList.contains('is-dim')) continue;
          if (state.focus && state.focus[n.id] == null) continue;
          var r = nodeRadius(n) + 1;
          var cx = Math.max(rect.x, Math.min(n.x, rect.x + rect.w));
          var cy = Math.max(rect.y, Math.min(n.y, rect.y + rect.h));
          var dx = cx - n.x;
          var dy = cy - n.y;
          if (dx * dx + dy * dy < r * r) return true;
        }
      }
    }
    return false;
  }

  function coversBox(boxes, rect) {
    for (var i = 0; i < boxes.length; i++) {
      var b = boxes[i];
      if (rect.x < b.x + b.w && rect.x + rect.w > b.x &&
          rect.y < b.y + b.h && rect.y + rect.h > b.y) return true;
    }
    return false;
  }

  function setTabbable(node) {
    state.tabbable = node;
    state.nodes.forEach(function (n) {
      if (n.circle) n.circle.setAttribute('tabindex', n === node ? '0' : '-1');
    });
  }

  // Roving tabindex: one node is in the tab order at a time, and the arrow keys
  // move between the nodes a filter leaves visible. Enter or Space opens the
  // details, so a large graph is one tab stop rather than one per page.
  function reachable(n) {
    return n.el && !n.el.classList.contains('is-dim') && !n.el.classList.contains('is-focus-far');
  }

  function ensureTabbable() {
    var current = state.tabbable;
    if (current && reachable(current)) return;
    for (var i = 0; i < state.nodes.length; i++) {
      var n = state.nodes[i];
      if (reachable(n)) {
        setTabbable(n);
        return;
      }
    }
    state.tabbable = null;
    state.nodes.forEach(function (n) {
      if (n.circle) n.circle.setAttribute('tabindex', '-1');
    });
  }

  function focusStep(from, step) {
    var total = state.nodes.length;
    var idx = from.index;
    for (var i = 0; i < total; i++) {
      idx = (idx + step + total) % total;
      var candidate = state.nodes[idx];
      if (reachable(candidate)) {
        setTabbable(candidate);
        candidate.circle.focus();
        return;
      }
    }
  }

  function focusEdge(last) {
    var visible = state.nodes.filter(reachable);
    if (!visible.length) return;
    var node = last ? visible[visible.length - 1] : visible[0];
    setTabbable(node);
    node.circle.focus();
  }

  // Walk the catalogue outward from one node. Two hops is the useful size for
  // a page; a tag hub is narrower and would otherwise pull in most of the
  // bundle through its own pages.
  function bfs(node, hops) {
    var seen = Object.create(null);
    var order = [node];
    seen[node.id] = 0;
    for (var i = 0; i < order.length; i++) {
      var current = order[i];
      var depth = seen[current.id];
      if (depth >= hops) continue;
      var links = state.adj[current.id] || [];
      for (var j = 0; j < links.length; j++) {
        var next = links[j].node;
        if (seen[next.id] == null) {
          seen[next.id] = depth + 1;
          order.push(next);
        }
      }
    }
    return { ids: seen, size: order.length };
  }

  function applyFocus() {
    var ids = state.focus;
    state.nodes.forEach(function (n) {
      var keepMatch = !!ids && !!state.query && n.matched;
      if (n.el) n.el.classList.toggle('is-focus-far', !!ids && ids[n.id] == null && !keepMatch);
    });
    app.classList.toggle('has-focus', !!ids);
    if (clearFocusLink) clearFocusLink.hidden = !ids;
    updateEdgeVisibility();
    state.edgeElements.forEach(function (item) {
      var e = item.edge;
      var on = !ids || (ids[e.from.id] != null && ids[e.to.id] != null) ||
        (!!state.query && e.from.matched && e.to.matched);
      item.el.classList.toggle('is-focus-far', !on);
    });
    ensureTabbable();
    scheduleLabels();
    renderList();
  }

  function focusOn(n, fit, hopsOverride) {
    var hops = hopsOverride || (n.kind === 'tag' ? 1 : 2);
    state.focusMissing = false;
    var found = bfs(n, hops);
    if (found.size > 120 && hops > 1) {
      hops = 1;
      found = bfs(n, hops);
    }
    state.focus = found.ids;
    state.focusCount = found.size;
    state.focusHops = hops;
    applyFocus();
    if (fit && found.size <= 300) {
      var bounds = boundsOf(found.ids);
      var cw = svg.clientWidth || 1000;
      var ch = svg.clientHeight || 700;
      var focusW = cw / FOCUS_SCALE;
      var focusH = ch / FOCUS_SCALE;
      // A neighbourhood that reaches across the whole drawing cannot be fitted
      // without losing the shapes, so stay with the node and let the panel
      // carry the list of far connections.
      if (bounds.w <= focusW && bounds.h <= focusH) {
        fitBounds(found.ids);
      } else {
        centerOn(n, focusW, focusH);
      }
    }
    updateStatus();
  }

  function clearFocus() {
    state.focus = null;
    state.focusCount = 0;
    state.focusHops = 0;
    applyFocus();
  }

  function directionLabel(dirs) {
    if (dirs['in'] && dirs.out) return 'linked both ways';
    return dirs.out ? 'linked from this page' : 'links to this page';
  }

  // One entry per neighbouring page or tag hub, plus the link totals the panel
  // reports. A tag edge is a relation but not a link, so the counts and the
  // per-neighbour badge read link edges only.
  function connections(n) {
    var links = state.adj[n.id] || [];
    var merged = Object.create(null);
    var list = [];
    var linksIn = 0;
    var linksOut = 0;
    links.forEach(function (link) {
      var entry = merged[link.node.id];
      if (!entry) {
        entry = { node: link.node, dirs: Object.create(null), links: 0 };
        merged[link.node.id] = entry;
        list.push(entry);
      }
      entry.dirs[link.dir] = true;
      if (link.kind !== 'link' && link.kind !== 'path') return;
      entry.links += 1;
      if (link.dir === 'in') linksIn += 1;
      else linksOut += 1;
    });
    list.sort(function (a, b) { return a.node.short.localeCompare(b.node.short); });
    return { list: list, linksIn: linksIn, linksOut: linksOut };
  }

  function select(n, withView, hops, restoring) {
    if (n.kind === 'site') {
      openSite(n.siteKey);
      return;
    }
    if (!restoring) state.pendingFocus = null;
    var keepFocus = details.contains(document.activeElement);
    state.selected = n;
    setTabbable(n);
    state.nodes.forEach(function (m) {
      if (m.el) m.el.classList.toggle('is-selected', m === n);
    });

    details.textContent = '';

    var heading = document.createElement('p');
    heading.className = 'graph-details-kind';
    heading.textContent = n.kind === 'tag' ? 'Tag hub' : n.stub ? 'Missing page' : (n.section ? 'Page / ' + n.section : 'Page');
    details.appendChild(heading);

    var title = document.createElement('h2');
    title.tabIndex = -1;
    title.textContent = n.short;
    if (n.short !== n.title) title.title = n.title;
    details.appendChild(title);

    // Hover is not the only way to the full title: the catalogue keeps it, and
    // a reader who cannot use a tooltip, or who is on a touch screen, opens it
    // here.
    if (n.short !== n.title) {
      var full = document.createElement('details');
      full.className = 'graph-details-full';
      var summary = document.createElement('summary');
      summary.textContent = 'Full title';
      var text = document.createElement('p');
      text.textContent = n.title;
      full.appendChild(summary);
      full.appendChild(text);
      details.appendChild(full);
    }

    var links = connections(n);
    var meta = document.createElement('p');
    meta.className = 'graph-details-meta';
    var bits = [
      countText(links.linksIn, 'link', 'links') + ' in',
      countText(links.linksOut, 'link', 'links') + ' out'
    ];
    if (n.site) bits.push(n.site);
    if (n.type) bits.push(n.type);
    if (n.status) bits.push(n.status);
    meta.textContent = bits.join(' / ');
    details.appendChild(meta);

    if (n.tags.length) {
      var row = document.createElement('p');
      row.className = 'graph-details-tags';
      n.tags.forEach(function (t) {
        var chip = document.createElement('span');
        chip.className = 'graph-tag';
        chip.textContent = '#' + t;
        row.appendChild(chip);
      });
      details.appendChild(row);
    }

    if (links.list.length) {
      var caption = document.createElement('p');
      caption.className = 'graph-details-kind';
      caption.textContent = countText(links.list.length, 'connection', 'connections');
      details.appendChild(caption);

      var list = document.createElement('ul');
      list.className = 'graph-neighbours';
      var shown = 0;
      function addConnection(entry) {
        var item = document.createElement('li');
        var button = document.createElement('button');
        button.type = 'button';
        button.className = 'graph-neighbour';
        button.textContent = entry.node.short;
        if (entry.node.short !== entry.node.title) button.title = entry.node.title;
        var label = entry.node.short + ', ' + directionLabel(entry.dirs);
        if (entry.links > 1) {
          var count = document.createElement('span');
          count.className = 'graph-neighbour-count';
          count.textContent = countText(entry.links, 'link', 'links');
          button.appendChild(count);
          label += ', ' + countText(entry.links, 'link', 'links');
        }
        button.setAttribute('aria-label', label);
        button.addEventListener('click', function () { select(entry.node, true); });
        item.appendChild(button);
        list.appendChild(item);
      }
      for (; shown < Math.min(40, links.list.length); shown++) addConnection(links.list[shown]);
      details.appendChild(list);
      if (shown < links.list.length) {
        var more = document.createElement('button');
        more.type = 'button';
        more.className = 'graph-more';
        more.textContent = 'Show all ' + links.list.length + ' connections';
        more.addEventListener('click', function () {
          var start = shown;
          for (; shown < links.list.length; shown++) addConnection(links.list[shown]);
          more.remove();
          var added = list.children[start];
          if (added) added.querySelector('button').focus();
        });
        details.appendChild(more);
      }
    }

    if (n.stub) {
      var note = document.createElement('p');
      note.textContent = 'This page is linked from the bundle but does not exist in it.';
      details.appendChild(note);
    }

    if (n.url) {
      var open = document.createElement('a');
      open.className = 'graph-open';
      open.href = n.url;
      open.textContent = n.kind === 'tag' ? 'Open tag page' : 'Open page';
      details.appendChild(open);
    }

    var clear = document.createElement('button');
    clear.type = 'button';
    clear.className = 'graph-clear';
    clear.textContent = 'Clear selection';
    clear.addEventListener('click', function () { clearSelection(); });
    details.appendChild(clear);

    details.hidden = false;
    if (keepFocus) title.focus();
    focusOn(n, !!withView, hops);
    updateListSelection(n);
    if (!restoring) syncURL('push');
  }

  function clearSelection(restoring) {
    if (!restoring) state.pendingFocus = null;
    var restoreGraphFocus = (clearFocusLink && document.activeElement === clearFocusLink) ||
      details.contains(document.activeElement);
    state.selected = null;
    state.nodes.forEach(function (n) {
      if (n.el) n.el.classList.remove('is-selected');
    });
    clearFocus();
    details.hidden = true;
    details.textContent = '';
    updateStatus();
    updateListSelection(null);
    if (!restoring) syncURL('push');
    if (restoreGraphFocus) {
      if (state.tabbable && state.tabbable.circle) state.tabbable.circle.focus();
      else fit.focus();
    }
  }

  function toSvg(clientX, clientY) {
    var pt = svg.createSVGPoint();
    pt.x = clientX;
    pt.y = clientY;
    var ctm = svg.getScreenCTM();
    if (!ctm) return { x: 0, y: 0 };
    return pt.matrixTransform(ctm.inverse());
  }

  function startDrag(ev, n) {
    if (ev.button !== 0 || n.kind === 'site') return;
    ev.stopPropagation();
    ev.preventDefault();
    swallowClick = false;
    state.dragging = n;
    state.dragMoved = false;
    state.dragFrom = { x: ev.clientX, y: ev.clientY };
    n.fixed = true;
    n.circle.setPointerCapture(ev.pointerId);
    svg.classList.add('is-dragging');
    // A drag should not reframe the view under the pointer, but the rest of
    // the graph can still fade to the dragged node's neighbourhood.
    select(n, false);
  }

  filter.addEventListener('input', function () {
    applyFilter();
    syncURL('replace');
  });
  if (siteSelect) {
    siteSelect.addEventListener('change', function () {
      if (siteSelect.value) {
        openSite(siteSelect.value);
        return;
      }
      state.site = '';
      state.siteTitle = '';
      state.siteMissing = false;
      state.selectedTags = [];
      relayoutGraph(true, 'push');
    });
  }
  if (typeSelect) {
    typeSelect.addEventListener('change', function () {
      state.typeFilter = typeSelect.value;
      state.typeMissing = false;
      relayoutGraph(true, 'push');
    });
  }
  if (logToggle && typeSelect) {
    logToggle.addEventListener('click', function () {
      typeSelect.value = logToggle.getAttribute('data-type');
      typeSelect.dispatchEvent(new Event('change'));
    });
  }
  kind.addEventListener('change', function () {
    applyFilter();
    syncURL('push');
  });
  function applyTrustMode() {
    var on = !!(trustCheck && trustCheck.checked);
    app.classList.toggle('color-trust', on);
    if (trustLegend) trustLegend.hidden = !on;
  }

  labels.addEventListener('change', applyLabels);
  if (trustCheck) {
    trustCheck.addEventListener('change', function () {
      applyTrustMode();
      syncURL('replace');
    });
  }
  if (sectionsCheck) {
    sectionsCheck.addEventListener('change', function () {
      state.clusterSections = sectionsCheck.checked;
      relayoutGraph(false);
    });
  }
  if (tagHubsCheck) {
    tagHubsCheck.addEventListener('change', function () {
      state.showTagHubs = tagHubsCheck.checked;
      updateTagKindOption();
      relayoutGraph(true);
    });
  }
  fit.addEventListener('click', function () { fitView(); });
  if (clearFocusLink) {
    clearFocusLink.addEventListener('click', function (ev) {
      ev.preventDefault();
      clearSelection();
      fitView();
    });
  }
  if (tagsMenu) {
    tagsMenu.addEventListener('change', function (ev) {
      if (!ev.target || ev.target.type !== 'checkbox') return;
      if (ev.target.id === 'graphTagSingles') return;
      var selected = [];
      var boxes = tagsList ? tagsList.querySelectorAll('input[type="checkbox"]:checked') : [];
      Array.prototype.forEach.call(boxes, function (box) {
        selected.push(box.value);
      });
      state.selectedTags = selected;
      updateTagSummary();
      applyFilter();
      syncURL('push');
    });
  }
  if (listNodes) {
    listNodes.addEventListener('keydown', function (ev) {
      if (ev.key !== 'ArrowDown' && ev.key !== 'ArrowUp' &&
          ev.key !== 'Home' && ev.key !== 'End') return;
      var buttons = listButtons();
      if (!buttons.length) return;
      var at = buttons.indexOf(document.activeElement);
      if (at < 0) at = 0;
      var next = at;
      if (ev.key === 'ArrowDown') next = Math.min(buttons.length - 1, at + 1);
      else if (ev.key === 'ArrowUp') next = Math.max(0, at - 1);
      else if (ev.key === 'Home') next = 0;
      else if (ev.key === 'End') next = buttons.length - 1;
      buttons.forEach(function (button, index) {
        button.tabIndex = index === next ? 0 : -1;
      });
      buttons[next].focus();
      ev.preventDefault();
    });
  }

  if (tagsDetails) {
    tagsDetails.addEventListener('toggle', function () {
      if (tagsDetails.open) {
        positionTagsMenu();
      } else {
        tagsMenu.style.left = '';
        tagsMenu.style.right = '';
      }
    });
    document.addEventListener('click', function (ev) {
      if (tagsDetails.open && !tagsDetails.contains(ev.target)) tagsDetails.open = false;
    });
  }

  // The hint follows the input device rather than the width, since a narrow
  // desktop window still has a wheel.
  function coarsePointer() {
    return !!(window.matchMedia && window.matchMedia('(hover: none) and (pointer: coarse)').matches);
  }

  // At phone width the filters collapse behind one button; the stylesheet
  // shows the panel only while it carries is-open.
  if (filtersBtn && filtersPanel) {
    filtersBtn.addEventListener('click', function () {
      var open = !filtersPanel.classList.contains('is-open');
      filtersPanel.classList.toggle('is-open', open);
      filtersBtn.setAttribute('aria-expanded', String(open));
    });
  }

  function openMenus() {
    return Array.prototype.slice.call(document.querySelectorAll('details.graph-menu[open]'));
  }
  document.addEventListener('click', function (ev) {
    openMenus().forEach(function (menu) {
      if (!menu.contains(ev.target)) menu.open = false;
    });
  });

  download.addEventListener('click', function () {
    if (!state.raw) return;
    var blob = new Blob([state.raw], { type: 'application/json' });
    var url = URL.createObjectURL(blob);
    var a = document.createElement('a');
    a.href = url;
    a.download = 'graph.json';
    document.body.appendChild(a);
    a.click();
    a.remove();
    setTimeout(function () { URL.revokeObjectURL(url); }, 1000);
  });

  svg.addEventListener('click', function (ev) {
    if (swallowClick) {
      swallowClick = false;
      return;
    }
    if (ev.target === svg) clearSelection();
  });

  svg.addEventListener('dblclick', function (ev) {
    if (ev.target.closest && ev.target.closest('.graph-node-group')) return;
    fitView();
  });

  svg.addEventListener('wheel', function (ev) {
    ev.preventDefault();
    zoomSettlesAt = Date.now() + 120;
    var v = state.view;
    var previousW = v.w;
    var factor = Math.exp(ev.deltaY * 0.0015);
    var maxW = Math.max(W, 4000);
    var nextW = Math.min(maxW, Math.max(180, v.w * factor));
    var nextH = nextW * (v.h / v.w);
    var pt = toSvg(ev.clientX, ev.clientY);
    v.x = pt.x - (pt.x - v.x) * (nextW / v.w);
    v.y = pt.y - (pt.y - v.y) * (nextH / v.h);
    v.w = nextW;
    v.h = nextH;
    applyView();
    if (state.overview && nextW < previousW) {
      state.overview = false;
      updateStatus();
    }
  }, { passive: false });

  svg.addEventListener('pointerdown', function (ev) {
    if (ev.button !== 0) return;
    if (ev.target.closest && ev.target.closest('.graph-node-group')) return;
    // A background press starts a new interaction, so any pending click from a
    // node that never produced one must not be swallowed.
    swallowClick = false;
    var ctm = svg.getScreenCTM();
    state.panning = {
      x: ev.clientX,
      y: ev.clientY,
      vx: state.view.x,
      vy: state.view.y,
      sx: ctm ? 1 / ctm.a : state.view.w / (svg.clientWidth || 1),
      sy: ctm ? 1 / ctm.d : state.view.h / (svg.clientHeight || 1),
      moved: false
    };
    svg.setPointerCapture(ev.pointerId);
    svg.classList.add('is-panning');
  });

  svg.addEventListener('pointermove', function (ev) {
    if (state.panning) {
      if (Math.abs(ev.clientX - state.panning.x) > 3 || Math.abs(ev.clientY - state.panning.y) > 3) {
        state.panning.moved = true;
      }
      state.view.x = state.panning.vx - (ev.clientX - state.panning.x) * state.panning.sx;
      state.view.y = state.panning.vy - (ev.clientY - state.panning.y) * state.panning.sy;
      applyView();
      return;
    }
    if (state.dragging) {
      var slop = ev.pointerType === 'touch' ? 10 : 3;
      if (Math.abs(ev.clientX - state.dragFrom.x) > slop ||
          Math.abs(ev.clientY - state.dragFrom.y) > slop) {
        state.dragMoved = true;
      }
      var pt = toSvg(ev.clientX, ev.clientY);
      state.dragging.x = pt.x;
      state.dragging.y = pt.y;
      clampToSectionCell(state.dragging);
      renderPositions();
    }
  });

  function endPointer(ev) {
    if (state.panning) {
      var panned = state.panning.moved;
      state.panning = null;
      svg.classList.remove('is-panning');
      if (svg.hasPointerCapture(ev.pointerId)) svg.releasePointerCapture(ev.pointerId);
      if (panned) swallowClick = true;
      state.cullView = null;
    }
    if (state.dragging) {
      var moved = state.dragMoved;
      state.dragging.fixed = false;
      state.dragging = null;
      state.dragMoved = false;
      state.cullView = null;
      svg.classList.remove('is-dragging');
      if (moved) swallowClick = true;
    }
    if (state.nodes.length) placeLabels();
    if (state.clusterSections) renderSections();
  }
  svg.addEventListener('pointerup', endPointer);
  svg.addEventListener('pointercancel', endPointer);

  document.addEventListener('keydown', function (ev) {
    var menus = ev.key === 'Escape' ? openMenus() : [];
    if (menus.length) {
      ev.preventDefault();
      menus.forEach(function (menu) { menu.open = false; });
      menus[0].querySelector('summary').focus();
      return;
    }
    if (ev.key === 'Escape' && tagsDetails && tagsDetails.open) {
      ev.preventDefault();
      tagsDetails.open = false;
      if (tagsSummary) tagsSummary.focus();
      return;
    }
    if (ev.key === 'Escape' && state.selected) clearSelection();
  });

  window.addEventListener('popstate', applyURLState);

  if (pathFind) pathFind.addEventListener('click', findPath);
  if (pathClear) pathClear.addEventListener('click', function () {
    clearPath(true);
    if (pathFind) pathFind.focus();
  });

  // A local face swaps in after first paint; widths measured against the
  // fallback would keep names overlapping for the life of the page.
  if (document.fonts && document.fonts.ready) {
    document.fonts.ready.then(function () {
      state.widths = Object.create(null);
      refitSectionLabels();
      scheduleLabels();
    });
  }

  window.addEventListener('resize', function () {
    if (tagsDetails && tagsDetails.open) positionTagsMenu();
    if (state.siteMap) {
      window.clearTimeout(mapResizeTimer);
      mapResizeTimer = window.setTimeout(function () {
        sizeWorld();
        layoutInitial();
        draw();
        simulateThenRender();
      }, 140);
      return;
    }
    applyView();
    if (!state.overview || !state.anchor || 11 * state.scale >= EDGE_MIN_TEXT_PX) return;
    var cw = svg.clientWidth || 1000;
    var ch = svg.clientHeight || 700;
    centerOn(state.anchor, cw / READABLE_SCALE, ch / READABLE_SCALE);
  });

  load();
})();
