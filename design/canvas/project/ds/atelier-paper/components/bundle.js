/* @ds-bundle: {"format":4,"namespace":"AtelierPaper","components":[{"name":"Button"},{"name":"SegmentedControl"},{"name":"Switch"},{"name":"Checkbox"},{"name":"Slider"},{"name":"PlayerBar"},{"name":"Picker"},{"name":"IconPicker"},{"name":"Field"},{"name":"Chip"},{"name":"Tabs"},{"name":"Breadcrumbs"},{"name":"SidebarRow"},{"name":"Menu"},{"name":"GridTile"},{"name":"FolderTile"},{"name":"ListRow"},{"name":"Table"},{"name":"Marked"},{"name":"Heading"},{"name":"PropertyList"},{"name":"LicenceBlock"},{"name":"RelationList"},{"name":"Disclosure"},{"name":"Badge"},{"name":"Status"},{"name":"StatusBar"},{"name":"Progress"},{"name":"DownloadRow"},{"name":"JobCard"},{"name":"Icon"},{"name":"Banner"},{"name":"SelectionBar"},{"name":"Toast"},{"name":"ToastHost"},{"name":"Dialog"},{"name":"EmptyState"},{"name":"Popover"},{"name":"MenuButton"},{"name":"MediumBadge"},{"name":"SourceChip"},{"name":"DropTarget"},{"name":"DragHint"},{"name":"TabState"},{"name":"LoadFailed"},{"name":"Swatch"},{"name":"PaletteStrip"},{"name":"Palette"},{"name":"InlineError"},{"name":"KeyHints"},{"name":"ReorderList"},{"name":"Card"},{"name":"Facts"},{"name":"Snippet"},{"name":"Article"},{"name":"Callout"},{"name":"Figure"},{"name":"PageNav"},{"name":"Wordmark"},{"name":"SiteHeader"},{"name":"SiteFooter"},{"name":"FeatureBlock"},{"name":"DownloadButton"},{"name":"FaceBox"},{"name":"FaceCutout"},{"name":"Strip"},{"name":"TitleBar"},{"name":"Reveal"},{"name":"TileWall"},{"name":"Showcase"},{"name":"FeatureTiles"},{"name":"PlayButton"},{"name":"ScrollStory"},{"name":"TryDemo"},{"name":"BlockFrame"},{"name":"ImageMap"},{"name":"Chart"},{"name":"CanvasFrame"},{"name":"PermissionList"},{"name":"TrustMark"},{"name":"ExtensionIcon"},{"name":"Chooser"},{"name":"ExtensionCard"},{"name":"SettingRow"},{"name":"Sparkline"},{"name":"LayoutMap"}]} */
(function () {
  'use strict';
  var React = window.React;
  var h = React.createElement;
  var useState = React.useState;

  function cx() {
    var out = [];
    for (var i = 0; i < arguments.length; i++) if (arguments[i]) out.push(arguments[i]);
    return out.join(' ');
  }
  function list(v) {
    if (Array.isArray(v)) return v;
    if (typeof v === 'string') return v.split(',').map(function (s) { return s.trim(); }).filter(Boolean);
    return [];
  }
  function has(v) { return v !== undefined && v !== null && v !== ''; }
  function useValue(value, defaultValue, onChange) {
    var s = useState(defaultValue);
    var controlled = value !== undefined;
    var current = controlled ? value : s[0];
    function set(v) { if (!controlled) s[1](v); if (onChange) onChange(v); }
    return [current, set];
  }

  var HEART = 'M8 13S2.5 9.8 2.5 6a2.75 2.75 0 0 1 5.5-.8A2.75 2.75 0 0 1 13.5 6c0 3.8-5.5 7-5.5 7z';
  var ICONS = {
    search: [['circle', { cx: 7, cy: 7, r: 4.5 }], ['path', { d: 'M10.5 10.5 14 14' }]],
    close: [['path', { d: 'M4 4l8 8M12 4l-8 8' }]],
    folder: [['path', { d: 'M2 4.5h4l1.5 1.5H14v6.5H2z' }]],
    check: [['path', { d: 'M3.5 8.5 6.5 11.5 12.5 4.5' }]],
    'chevron-down': [['path', { d: 'M4 6l4 4 4-4' }]],
    'chevron-right': [['path', { d: 'M6 4l4 4-4 4' }]],
    'chevron-left': [['path', { d: 'M10 4 6 8l4 4' }]],
    'arrow-left': [['path', { d: 'M13 8H3M7 4 3 8l4 4' }]],
    'arrow-right': [['path', { d: 'M3 8h10M9 4l4 4-4 4' }]],
    'arrow-up': [['path', { d: 'M8 13V3M4 7l4-4 4 4' }]],
    plus: [['path', { d: 'M8 3v10M3 8h10' }]],
    pause: [['path', { d: 'M5.5 3.5v9M10.5 3.5v9' }]],
    play: [['path', { d: 'M5.5 3.5v9L12 8z' }]],
    lock: [['rect', { x: 3.5, y: 7.5, width: 9, height: 6, rx: 1.5 }], ['path', { d: 'M5.5 7.5V5.5a2.5 2.5 0 0 1 5 0v2' }]],
    tag: [['path', { d: 'M2.5 2.5h5l6 6-5 5-6-6z' }], ['circle', { cx: 5.5, cy: 5.5, r: 0.8 }]],
    image: [['rect', { x: 2, y: 3, width: 12, height: 10, rx: 1.5 }], ['path', { d: 'M2 11l3.5-3.5L8.5 10.5l2-2L14 12' }]],
    trash: [['path', { d: 'M3 4.5h10M6.5 4.5V3h3v1.5M4.5 4.5l.5 8.5h6l.5-8.5' }]],
    // The icons a pin in the sidebar can take (with folder, image and tag above).
    pin: [['path', { d: 'M6 2.5h4M7 2.5v4L4.5 9h7L9 6.5v-4M8 9v4.5' }]],
    star: [['path', { d: 'M8 2l1.76 3.57 3.94.57-2.85 2.78.67 3.93L8 11l-3.52 1.85.67-3.93L2.3 6.14l3.94-.57z' }]],
    heart: [['path', { d: HEART }]],
    // The one filled icon: the heart of a pressed toggle (a picture in favourites).
    'heart-filled': [['path', { d: HEART, fill: 'currentColor' }]],
    bookmark: [['path', { d: 'M4.5 2.5h7v11L8 10.5l-3.5 3z' }]],
    images: [['rect', { x: 2, y: 5.5, width: 9.5, height: 8, rx: 1.5 }], ['path', { d: 'M4.5 3h8a1.5 1.5 0 0 1 1.5 1.5V11M2 11.5l3-3 3.5 3.5' }]],
    palette: [['path', { d: 'M8 2.5a5.5 5.5 0 0 0 0 11c1 0 1.5-.6 1.5-1.4 0-1 .7-1.6 1.6-1.6h1a1.9 1.9 0 0 0 1.4-1.9A5.8 5.8 0 0 0 8 2.5z' }], ['circle', { cx: 5.5, cy: 7.8, r: 0.5 }], ['circle', { cx: 7, cy: 5.4, r: 0.5 }], ['circle', { cx: 9.8, cy: 5.6, r: 0.5 }]],
    brush: [['path', { d: 'M13.5 2.5 8.5 7.5M8.5 7.5c-1.5-.5-3 0-3.3 1.8-.3 1.7-1.2 3-2.7 4.2 2.5.3 5.3-.3 6.1-2.3.5-1.2.4-2.6-.1-3.7z' }]],
    pencil: [['path', { d: 'M10.5 2.5l3 3L6 13H3v-3zM9 4l3 3' }]],
    user: [['circle', { cx: 8, cy: 5.5, r: 2.5 }], ['path', { d: 'M3 13.5c.6-2.6 2.6-4 5-4s4.4 1.4 5 4' }]],
    users: [['circle', { cx: 6, cy: 5.5, r: 2.2 }], ['path', { d: 'M2 13c.5-2.3 2.1-3.6 4-3.6s3.5 1.3 4 3.6M10.5 3.4a2.2 2.2 0 0 1 0 4.2M11.5 9.6c1.3.4 2.2 1.6 2.5 3.4' }]],
    camera: [['path', { d: 'M2 5.5h3l1.2-2h3.6l1.2 2h3v7.5H2z' }], ['circle', { cx: 8, cy: 9, r: 2.3 }]],
    film: [['rect', { x: 2.5, y: 2.5, width: 11, height: 11, rx: 1.5 }], ['path', { d: 'M5.5 2.5v11M10.5 2.5v11M2.5 6h3M2.5 10h3M10.5 6h3M10.5 10h3' }]],
    book: [['path', { d: 'M8 4.5C6.8 3.5 5 3 2.5 3v9.5c2.5 0 4.3.5 5.5 1.5 1.2-1 3-1.5 5.5-1.5V3C11 3 9.2 3.5 8 4.5zM8 4.5V14' }]],
    flag: [['path', { d: 'M3.5 14V2.5M3.5 3H12l-2 3 2 3H3.5' }]],
    box: [['path', { d: 'M2.5 5 8 2.5 13.5 5v6.5L8 14l-5.5-2.5zM2.5 5 8 7.5 13.5 5M8 7.5V14' }]],
    home: [['path', { d: 'M2.5 7.5 8 3l5.5 4.5M4 6.5V13h3v-3.5h2V13h3V6.5' }]],
    download: [['path', { d: 'M8 2.5v8M4.5 7 8 10.5 11.5 7M3 13.5h10' }]],
    cloud: [['path', { d: 'M4.5 12.5a3 3 0 0 1-.4-6 4 4 0 0 1 7.7-.9 3.4 3.4 0 0 1 .2 6.9z' }]],
    sparkle: [['path', { d: 'M8 2.5c.4 3 1.5 4.6 5.5 5.5-4 .9-5.1 2.5-5.5 5.5-.4-3-1.5-4.6-5.5-5.5 4-.9 5.1-2.5 5.5-5.5z' }]],
    eye: [['path', { d: 'M1.5 8S4 3.5 8 3.5 14.5 8 14.5 8 12 12.5 8 12.5 1.5 8 1.5 8z' }], ['circle', { cx: 8, cy: 8, r: 2 }]],
    layers: [['path', { d: 'M8 2.5l5.5 3L8 8.5l-5.5-3zM2.5 8.5 8 11.5l5.5-3M2.5 11 8 14l5.5-3' }]],
    // The viewer's tools.
    'rotate-left': [['path', { d: 'M2.5 8A5.5 5.5 0 1 0 4.1 4.1M3.5 1.5v3h3' }]],
    'rotate-right': [['path', { d: 'M13.5 8A5.5 5.5 0 1 1 11.9 4.1M12.5 1.5v3h-3' }]],
    'flip-horizontal': [['path', { d: 'M8 2.5v11M5.5 4.5v8H2zM10.5 4.5v8H14z' }]],
    'flip-vertical': [['path', { d: 'M2.5 8h11M4.5 5.5h8V2zM4.5 10.5h8V14z' }]],
    'zoom-in': [['circle', { cx: 7, cy: 7, r: 4.5 }], ['path', { d: 'M10.5 10.5 14 14M5 7h4M7 5v4' }]],
    'zoom-out': [['circle', { cx: 7, cy: 7, r: 4.5 }], ['path', { d: 'M10.5 10.5 14 14M5 7h4' }]],
    // A video's player (board 256): its sound, off, and its subtitles.
    speaker: [['path', { d: 'M2.5 6v4h2.5L8.5 13V3L5 6H2.5M11 5.8a3 3 0 0 1 0 4.4M12.8 4a5.5 5.5 0 0 1 0 8' }]],
    'speaker-off': [['path', { d: 'M2.5 6v4h2.5L8.5 13V3L5 6H2.5M11 6.5l3 3M14 6.5l-3 3' }]],
    subtitles: [['path', { d: 'M2 3.5h12v9H2zM4.5 7.5h3M9.5 7.5h2M4.5 10h2M8.5 10h3' }]],
    'full-screen': [['path', { d: 'M2.5 6V2.5H6M10 2.5h3.5V6M13.5 10v3.5H10M6 13.5H2.5V10' }]],
    'exit-full-screen': [['path', { d: 'M6 2.5V6H2.5M13.5 6H10V2.5M10 13.5V10h3.5M2.5 10H6v3.5' }]],
    // A mark that something waits for an answer, in warn beside its words.
    alert: [['path', { d: 'M8 2.5 14 13H2z' }], ['path', { d: 'M8 6.5v3M8 11.5v.01' }]],
    // A page: a file's name, a sidecar file (SourceChip).
    file: [['path', { d: 'M4 2.5h5l3 3v8H4zM9 2.5v3h3M6 9h4M6 11h3' }]],
    // Find similar: a picture with a magnifier (GridTile's action).
    'find-similar': [['rect', { x: 1.5, y: 2.5, width: 9, height: 7.5, rx: 1.5 }], ['path', { d: 'M1.5 8.5 4.5 5.5 7 8' }], ['circle', { cx: 11, cy: 11, r: 2.5 }], ['path', { d: 'M12.8 12.8 14.5 14.5' }]],
    // A tag's kind where kinds are mixed: a character's mask, a subject's target, meta's info mark (the other kinds
    // take book, user, pencil and tag; a medium its group's icon).
    mask: [['path', { d: 'M2.5 3.5c3.6 1.2 7.4 1.2 11 0V8c0 3.2-2.4 5.5-5.5 5.5S2.5 11.2 2.5 8z' }], ['path', { d: 'M5 7.5h1.8M9.2 7.5H11M6.3 10.4c1 .7 2.4.7 3.4 0' }]],
    target: [['circle', { cx: 8, cy: 8, r: 5.5 }], ['circle', { cx: 8, cy: 8, r: 2.5 }], ['path', { d: 'M8 8v.01' }]],
    info: [['circle', { cx: 8, cy: 8, r: 5.5 }], ['path', { d: 'M8 7.5V11M8 5.2v.01' }]],
    // The window's own caption buttons (board 101): a line and a box, as Windows draws them; restore, two boxes, the
    // maximise button's face while the window is maximised (board 180).
    minimise: [['path', { d: 'M3 8h10' }]],
    maximise: [['path', { d: 'M3.5 3.5h9v9h-9z' }]],
    restore: [['path', { d: 'M3.5 5.5h7v7h-7z' }], ['path', { d: 'M5.5 5.5v-2h7v7h-2' }]],
    // A picture's size (board 114): a portrait frame and a landscape frame, overlapping.
    dimensions: [['rect', { x: 2.5, y: 2.5, width: 6, height: 11, rx: 1 }], ['rect', { x: 5.5, y: 7.5, width: 8, height: 6, rx: 1 }]],
    // The guide and the site (boards 138 to 145): a question mark in a ring opens the guide, three lines a narrow
    // page's menu, an arrow out of a box a page that opens outside the app.
    help: [['circle', { cx: 8, cy: 8, r: 5.5 }], ['path', { d: 'M6.4 6.4a1.7 1.7 0 1 1 2.4 1.5c-.5.3-.8.6-.8 1.2v.3M8 11.3v.01' }]],
    menu: [['path', { d: 'M2.5 4.5h11M2.5 8h11M2.5 11.5h11' }]],
    external: [['path', { d: 'M9.5 2.5h4v4M13.5 2.5 7.5 8.5M11.5 9.5v4h-9v-9h4' }]],
    // Extensions (boards 189 to 200): a puzzle piece for an extension, a shield and a key for who made it, a turn
    // of arrows for refresh, three dots for a frame's menu, a prompt for a command it starts.
    extension: [['path', { d: 'M3 5.5h2.2a1.3 1.3 0 1 1 2.6 0H10v2.2a1.3 1.3 0 1 1 0 2.6V13H7.8a1.3 1.3 0 1 0-2.6 0H3V10.3a1.3 1.3 0 1 0 0-2.6z' }]],
    shield: [['path', { d: 'M8 2 13 4v3.5c0 3-2.2 5.3-5 6.5-2.8-1.2-5-3.5-5-6.5V4z' }], ['path', { d: 'm5.8 8 1.6 1.6L10.4 6.6' }]],
    key: [['circle', { cx: 5.5, cy: 10.5, r: 2.5 }], ['path', { d: 'M7.3 8.7 13 3M11 5l1.5 1.5M9.5 6.5 11 8' }]],
    refresh: [['path', { d: 'M13 8a5 5 0 1 1-1.5-3.6M13 2.5v3h-3' }]],
    more: [['circle', { cx: 3.5, cy: 8, r: 0.6, fill: 'currentColor' }], ['circle', { cx: 8, cy: 8, r: 0.6, fill: 'currentColor' }], ['circle', { cx: 12.5, cy: 8, r: 0.6, fill: 'currentColor' }]],
    terminal: [['rect', { x: 2, y: 3, width: 12, height: 10, rx: 1.5 }], ['path', { d: 'm4.5 6.5 2 1.5-2 1.5M8 10h3' }]]
  };

  function Icon(p) {
    var size = parseFloat(p.size) || 16;
    var parts = ICONS[p.name] || [];
    return h('svg', {
      className: cx('ap-icon', p.className), width: size, height: size, viewBox: '0 0 16 16', fill: 'none',
      stroke: 'currentColor', strokeWidth: 1.5, strokeLinecap: 'round', strokeLinejoin: 'round',
      'aria-hidden': p.label ? undefined : true, role: p.label ? 'img' : undefined, 'aria-label': p.label
    }, parts.map(function (s, i) { return h(s[0], Object.assign({ key: i }, s[1])); }));
  }

  function Button(p) {
    var variant = p.variant || 'quiet';
    // Disabled with a reason: aria-disabled keeps it in the tab order, the reason its tooltip and its description.
    var why = p.disabled && p.reason ? p.reason : null;
    var whyId = React.useId() + 'why';
    return h('button', {
      type: p.type || 'button', disabled: why ? undefined : p.disabled, 'aria-disabled': why ? true : undefined,
      'aria-describedby': why ? whyId : undefined,
      onClick: why || p.busy ? function (e) { e.preventDefault(); } : p.onClick, 'aria-label': p['aria-label'], title: why || p.title,
      'aria-pressed': p.pressed === undefined ? undefined : !!p.pressed, 'aria-busy': p.busy || undefined,
      'aria-expanded': p.expanded === undefined ? undefined : !!p.expanded,
      className: cx('ap-btn', 'ap-btn--' + variant, p.size === 'sm' && 'ap-btn--sm', p.size === 'xs' && 'ap-btn--xs', p.iconOnly && 'ap-btn--icon',
        p.shape === 'round' && 'ap-btn--round', p.muted && 'is-muted', p.busy && 'is-busy', p.focused && 'ap-focus', p.className)
    }, p.busy ? h('span', { className: 'ap-btn__busy', 'aria-hidden': true }) : (p.icon ? h(Icon, { name: p.icon }) : null), p.iconOnly ? null : p.children, why ? h('span', { id: whyId, className: 'ap-btn__why' }, why) : null);
  }

  function SegmentedControl(p) {
    var opts = list(p.options).map(function (o) { return typeof o === 'string' ? { value: o, label: o } : o; });
    var st = useValue(p.value, p.defaultValue !== undefined ? p.defaultValue : (opts[0] && opts[0].value), p.onChange);
    var group = React.useRef(null);
    var on = opts.map(function (o) { return !o.disabled; });
    var stop = opts.some(function (o) { return o.value === st[0] && !o.disabled; }) ? st[0] : (opts.filter(function (o) { return !o.disabled; })[0] || {}).value;
    // A radio group: one Tab stop (the chosen), the arrows move and choose past a disabled choice, Home and End.
    function onKeyDown(e) {
      var at = opts.map(function (o) { return o.value; }).indexOf(stop);
      var next = segmentStep(e.key, at, on);
      if (next < 0) return;
      e.preventDefault();
      st[1](opts[next].value);
      var b = group.current && group.current.querySelectorAll('button')[next];
      if (b) b.focus();
    }
    return h('div', { ref: group, className: cx('ap-seg', p.fill && 'ap-seg--fill', p.className), role: 'radiogroup', 'aria-label': p['aria-label'], onKeyDown: onKeyDown },
      opts.map(function (o) {
        return h('button', { key: o.value, type: 'button', role: 'radio', 'aria-checked': o.value === st[0], tabIndex: o.value === stop ? 0 : -1, disabled: o.disabled, title: o.title, onClick: function () { st[1](o.value); } }, o.label);
      }));
  }
  var SEG_STEPS = { ArrowLeft: -1, ArrowUp: -1, ArrowRight: 1, ArrowDown: 1 };
  function segmentStep(key, at, enabled) {
    var n = enabled.length;
    if (key === 'Home') return enabled.indexOf(true);
    if (key === 'End') return enabled.lastIndexOf(true);
    var step = SEG_STEPS[key];
    if (!step) return -1;
    for (var i = 1; i <= n; i++) { var next = (((at + step * i) % n) + n) % n; if (enabled[next]) return next; }
    return -1;
  }

  function Switch(p) {
    var st = useValue(p.checked, !!p.defaultChecked, p.onChange);
    return h('button', {
      type: 'button', role: 'switch', id: p.id, title: p.title, 'aria-checked': !!st[0], 'aria-label': p['aria-label'], 'aria-describedby': p['aria-describedby'], disabled: p.disabled,
      className: cx('ap-switch', p.className), onClick: function () { st[1](!st[0]); }
    }, h('span', { className: 'ap-switch__track' }, h('span', { className: 'ap-switch__knob' })), p.label || p.children ? h('span', null, p.label || p.children) : null);
  }

  // checked is true, false or 'mixed' (some of what it stands for are ticked). A click on a mixed box ticks it.
  function Checkbox(p) {
    var st = useValue(p.checked, p.defaultChecked === 'mixed' ? 'mixed' : !!p.defaultChecked, p.onChange);
    var mixed = st[0] === 'mixed';
    var on = !mixed && !!st[0];
    return h('button', {
      type: 'button', role: 'checkbox', 'aria-checked': mixed ? 'mixed' : on, 'aria-label': p['aria-label'], disabled: p.disabled,
      className: cx('ap-check', p.onPicture && 'ap-check--picture', p.className), onClick: function () { st[1](!on); }
    }, h('span', { className: 'ap-check__box' }, mixed ? h('span', { className: 'ap-check__dash' }) : on ? h(Icon, { name: 'check', size: 12 }) : null), p.label || p.children ? h('span', null, p.label || p.children) : null);
  }

  function Slider(p) {
    var input = { type: 'range', min: p.min || 0, max: p.max || 100, step: p.step, disabled: p.disabled || undefined, 'aria-label': p['aria-label'] || p.label, 'aria-valuetext': p.valueText, title: p.title || p.valueText };
    // The parent keeps the value, as in the app: the thumb shows a new one only once the parent sets it.
    input.value = p.value !== undefined ? p.value : 0;
    input.onChange = function (e) { if (p.onChange) p.onChange(Number(e.target.value)); };
    return h('label', { className: cx('ap-slider', p.fill && 'ap-slider--fill', p.className) }, p.label ? h('span', null, p.label) : null, h('input', input));
  }

  // The bar under a video, or over it in full screen; the parent keeps every value.
  function PlayerBar(p) {
    var l = p.labels || {};
    function tool(icon, label, press) { return h(Button, { variant: 'plain', icon: icon, iconOnly: true, 'aria-label': label, title: label, onClick: press }); }
    return h('div', {
      className: cx('ap-player', p.floating && 'ap-player--floating', p.className),
      onKeyDown: function (e) { if (e.key === ' ' && e.target.tagName === 'INPUT') { e.preventDefault(); if (p.onToggle) p.onToggle(); } },
      onPointerUp: function (e) { if (e.target.tagName === 'INPUT') e.target.blur(); }
    },
      tool(p.playing ? 'pause' : 'play', p.playing ? l.pause || 'Pause' : l.play || 'Play', p.onToggle),
      h('span', { className: 'ap-player__time' }, p.atText),
      h('div', { className: 'ap-player__place', onKeyDown: function (e) {
        var by = { ArrowLeft: -1, ArrowDown: -1, ArrowRight: 1, ArrowUp: 1 }[e.key];
        if (!by || e.ctrlKey || e.altKey) return;
        e.preventDefault();
        if (p.onStep) p.onStep(by);
      } }, h(Slider, { fill: true, 'aria-label': l.place || 'Place in the video', value: p.at || 0, max: p.length || 1, step: 0.1, valueText: p.placeText, disabled: !p.length, onChange: p.onSeek })),
      h('span', { className: 'ap-player__time' }, p.lengthText),
      tool(p.muted ? 'speaker-off' : 'speaker', p.muted ? l.unmute || 'Turn the sound on' : l.mute || 'Mute', p.onMute),
      h(Slider, { 'aria-label': l.volume || 'Volume', value: p.muted ? 0 : p.volume, valueText: p.volumeText, onChange: p.onVolume }),
      p.children,
      tool(p.fullScreen ? 'exit-full-screen' : 'full-screen', p.fullScreen ? l.leaveFullScreen || 'Leave full screen' : l.fullScreen || 'Full screen', p.onFullScreen));
  }

  function Picker(p) {
    var whole = has(p.title) ? p.title : has(p.value) && typeof p.value === 'string' ? p.value : undefined;
    return h('button', { type: 'button', className: cx('ap-picker', p.fill && 'ap-picker--fill', p.size === 'lg' && 'ap-picker--lg', p.className), onClick: p.onClick, disabled: p.disabled || undefined, title: whole, 'aria-haspopup': p.expanded === undefined ? undefined : 'menu', 'aria-expanded': p.expanded === undefined ? undefined : !!p.expanded },
      p.label ? h('span', { className: 'ap-picker__label' }, p.label) : null,
      h('span', { className: cx('ap-picker__value', p.mono && (p.value || p.children) && 'ap-mono', !p.value && !p.children && 'is-empty') }, p.value || p.children || p.placeholder),
      h(Icon, { name: 'chevron-down', size: 12 }));
  }

  // What a numbers-only field takes as typed: a number on its way, one sign, one point or comma.
  var NUMBER_TYPED = /^[-+]?\d*(?:[.,]\d*)?$/;

  // A text cut to the most characters, counted as code points (an emoji is one), as a form's check counts them.
  function within(text, most) {
    var chars = Array.from(text);
    return most && chars.length > most ? chars.slice(0, most).join('') : text;
  }

  // A field that is not typed in: its label over the control, a group named by it and described by the line under it.
  function FieldControl(p) {
    var id = React.useId();
    var below = p.error || p.hint ? id + 'below' : undefined;
    return h('div', { className: cx('ap-field', p.className), role: 'group', 'aria-labelledby': p.label ? id + 'label' : undefined, 'aria-describedby': below, 'aria-invalid': p.error ? true : undefined },
      p.label ? h('span', { id: id + 'label', className: 'ap-field__label' }, p.label) : null,
      p.control,
      p.error ? h('span', { id: below, className: 'ap-field__error' }, p.error) : p.hint ? h('span', { id: below, className: 'ap-field__hint' }, p.hint) : null);
  }

  function Field(p) {
    var good = React.useRef(p.value !== undefined ? p.value : (p.defaultValue || ''));
    if (p.control != null) return h(FieldControl, p);
    var multi = p.multiline && p.rows ? p.rows : 0;
    var input = { className: cx('ap-field__input', p.numeric && 'ap-field__input--numeric'), placeholder: p.placeholder, spellCheck: p.numeric ? false : p.spellcheck, 'aria-label': p.label ? undefined : (p['aria-label'] || p.placeholder), 'aria-invalid': p.error ? true : undefined, readOnly: p.readOnly || undefined, disabled: p.disabled || undefined, rows: multi || undefined };
    if (!p.multiline) input.type = p.secret ? 'password' : (p.type || 'text');
    if (p.numeric) { input.inputMode = 'decimal'; input.autoComplete = 'off'; }
    var take = function (e) {
      var text = e.target.value;
      if (p.numeric && !NUMBER_TYPED.test(text)) { e.target.value = good.current; return; }
      text = within(text, p.maxLength);
      if (text !== e.target.value) e.target.value = text;
      good.current = text;
      if (p.onChange) p.onChange(text);
    };
    if (p.onChange) { input.value = p.value || ''; good.current = input.value; }
    else input.defaultValue = p.value !== undefined ? p.value : p.defaultValue;
    input.onChange = take;
    var icon = p.icon || (p.search ? 'search' : null);
    return h('div', { className: cx('ap-field', p.below === 'float' && 'ap-field--float', p.className) }, h('label', { className: 'ap-field__main' },
      p.label ? h('span', { className: 'ap-field__label' }, p.label) : null,
      h('span', { className: cx('ap-field__well', (p.search || p.rounded) && 'ap-field__well--search', p.size === 'lg' && 'ap-field__well--lg', p.multiline && 'ap-field__well--multi', multi && 'ap-field__well--rows', p.ground === 'panel' && 'ap-field__well--panel', p.error && 'is-error', p.focused && 'is-focus'), style: multi ? { '--ap-rows': multi } : undefined },
        icon ? h(Icon, { name: icon }) : null,
        p.children,
        h(p.multiline ? 'textarea' : 'input', input),
        p.keyHint ? h('span', { className: 'ap-badge ap-badge--key' }, p.keyHint) : null)),
      p.error ? h('span', { className: 'ap-field__error' }, p.error) : p.hint ? h('span', { className: 'ap-field__hint' }, p.hint) : null);
  }

  function Chip(p) {
    var variant = p.variant || 'tag';
    var pressable = !!(p.onClick || p.pressable);
    var hasMenu = !!(p.onMenu || p.menu);
    var body = [
      has(p.kind) ? h('span', { className: 'ap-chip__kind' }, p.kind) : null,
      p.warning ? h('span', { className: 'ap-chip__warn', title: p.warningLabel }, h(Icon, { name: 'alert', size: 12, label: p.warningLabel })) : null,
      has(p.swatch) ? h(Swatch, { key: 'swatch', color: p.swatch, size: 'xs' }) : null,
      p.truncate ? h('span', { key: 'name', className: 'ap-chip__name' }, p.children) : p.children,
      has(p.count) ? h('span', { className: 'ap-chip__conf' }, p.count) : null,
      has(p.confidence) ? h('span', { className: 'ap-chip__conf' }, p.confidence + '%') : null,
      pressable && p.pressIcon ? h('span', { className: 'ap-chip__act', 'aria-hidden': true }, h(Icon, { name: p.pressIcon, size: 12 })) : null];
    // With a press, the chip is one stop for Tab: Backspace on the press does what the cross does; Delete does not.
    // Shift+F10 or the menu key on the press opens the chip's menu, as its button does.
    var menu = hasMenu ? h('button', { type: 'button', className: 'ap-chip__menu', 'aria-label': p.menuLabel || 'More', 'aria-haspopup': 'menu', 'aria-expanded': p.menuOpen ? true : false, tabIndex: pressable ? -1 : undefined, onClick: p.onMenu }, h(Icon, { name: 'chevron-down', size: 10 })) : null;
    var x = p.onRemove || p.removable ? h('button', { type: 'button', className: 'ap-chip__x', 'aria-label': p.removeLabel || 'Remove tag', tabIndex: pressable ? -1 : undefined, onClick: p.onRemove }, h(Icon, { name: 'close', size: 10 })) : null;
    function onKeyDown(e) {
      if (e.key === 'Backspace' && p.onRemove) { e.preventDefault(); p.onRemove(); return; }
      if ((e.key === 'ContextMenu' || (e.shiftKey && e.key === 'F10')) && p.onMenu) { e.preventDefault(); p.onMenu(); }
    }
    var kids = pressable ? [h.apply(null, ['button', { type: 'button', className: 'ap-chip__press', 'aria-label': p.pressLabel, onClick: p.onClick, onKeyDown: onKeyDown }].concat(body)), menu, x] : body.concat([menu, x]);
    return h.apply(null, ['span', { className: cx('ap-chip', 'ap-chip--' + variant, p.truncate && 'ap-chip--truncate', p.muted && 'is-muted', pressable && 'is-pressable', p.warning && 'has-warning', p.className), title: p.title, onContextMenu: p.onContextMenu }].concat(kids));
  }

  function Badge(p) {
    return h('span', { className: cx('ap-badge', 'ap-badge--' + (p.variant || 'count'), p.marked && 'is-marked', p.className) }, p.children);
  }

  // The one way to show a state: a dot (or an icon) in the tone and a word. Inline by default; shape 'pill' is the
  // window's one summary of the background work, at the right of the tab strip, with at most one button.
  function Status(p) {
    var tone = p.tone || 'idle';
    if (p.shape === 'pill') {
      return h('div', { className: cx('ap-pill', 'ap-pill--' + tone, p.ground === 'raised' && 'ap-pill--raised', p.className), role: 'status' },
        p.icon ? h(Icon, { name: p.icon, size: 12 }) : null,
        p.onOpen ? h('button', { type: 'button', className: 'ap-pill__open', onClick: p.onOpen }, p.children) : h('span', null, p.children),
        p.action ? h('span', { className: 'ap-pill__action' }, h(Button, Object.assign({ size: 'xs' }, p.actionState, { onClick: p.onAction }), p.action)) : null,
        p.menu != null && !p.action ? h('span', { className: 'ap-pill__menu' }, p.menu) : null);
    }
    return h('span', { className: cx('ap-status', 'ap-status--' + tone, p.icon && 'ap-status--icon', p.className) },
      p.icon ? h(Icon, { name: p.icon, size: 12 }) : h('i', { 'aria-hidden': true }),
      h('span', null, p.children),
      has(p.detail) ? h('span', { className: 'ap-status__detail' }, p.detail) : null,
      p.action ? h(Button, Object.assign({ size: 'xs', variant: 'plain' }, p.actionState, { onClick: p.onAction }), p.action) : null);
  }

  // The window's last line, under every tab (board 110): the screen's own counts at the left, then a segment per
  // part of the background work, each a Status in a button that opens the Queue at its section, then the version.
  function StatusBar(p) {
    var items = list(p.items);
    return h('footer', { className: cx('ap-statusbar', p.className), 'aria-label': p['aria-label'] },
      h('span', { className: 'ap-statusbar__start' }, p.start),
      items.map(function (it) {
        var inner = h(Status, { tone: it.tone, icon: it.icon, detail: it.detail }, it.label);
        var cls = cx('ap-statusbar__seg', p.hovered !== undefined && p.hovered === it.key && 'is-hover', p.focused !== undefined && p.focused === it.key && 'is-focus');
        return it.onOpen || p.hovered !== undefined || p.focused !== undefined
          ? h('button', { key: it.key, type: 'button', className: cls, title: it.title, onClick: it.onOpen && function (e) { it.onOpen(e.currentTarget); } }, inner)
          : h('span', { key: it.key, className: cls, title: it.title }, inner);
      }),
      has(p.end) ? h('span', { className: 'ap-statusbar__end ap-mono' }, p.end) : null);
  }

  // What a file is, on its tile or in its panel: Photo, Art, AI-generated, Screenshot. Filled when a person
  // confirmed it, dashed when a model only suggested it, as a Chip is.
  function MediumBadge(p) {
    var suggested = p.state === 'suggested';
    return h('span', {
      className: cx('ap-medium', suggested && 'ap-medium--suggested', p.className),
      title: p.title || (has(p.stateLabel) ? p.children + ', ' + p.stateLabel : undefined)
    }, p.children, suggested && has(p.confidence) ? h('span', { className: 'ap-medium__conf' }, p.confidence + '%') : null);
  }

  var SOURCE_ICONS = { filename: 'file', sidecar: 'file', metadata: 'box', origin: 'download', tagger: 'sparkle', description: 'eye', examples: 'eye', image: 'image', caption: 'book', hand: 'user', other: 'search' };
  // Where a suggestion came from, beside it: the source in words, the model or the format, and its own score.
  // Not a tag: a small raised label in mute, never filled or dashed.
  function SourceChip(p) {
    var source = p.source || 'other';
    return h(p.onClick ? 'button' : 'span', {
      type: p.onClick ? 'button' : undefined, onClick: p.onClick,
      className: cx('ap-source', 'ap-source--' + source, p.onClick && 'is-pressable', p.className), title: p.title
    },
      h(Icon, { name: SOURCE_ICONS[source] || 'search', size: 12 }),
      has(p.label) || p.children ? h('span', { className: 'ap-source__label' }, p.label || p.children) : null,
      has(p.detail) ? h('span', { className: 'ap-source__detail' }, p.detail) : null,
      has(p.score) ? h('span', { className: 'ap-source__score' }, p.score) : null);
  }

  // Whether text on a colour reads better dark than light: the colour's relative luminance against the middle.
  function darkOn(hex) {
    var m = /^#?([0-9a-f]{6})$/i.exec(hex || '');
    if (!m) return true;
    var n = parseInt(m[1], 16);
    var lin = [n >> 16, (n >> 8) & 255, n & 255].map(function (c) { c = c / 255; return c <= 0.04045 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4); });
    return 0.2126 * lin[0] + 0.7152 * lin[1] + 0.0722 * lin[2] > 0.18;
  }

  // One colour: a square of it with a fine edge, and when given its hex code and its share of the image. A press
  // searches by it or picks it; picked, a check on it. No colour is a dashed empty square.
  var SWATCH_SIZES = { xs: 1, sm: 1, md: 1, lg: 1 };
  function Swatch(p) {
    var size = SWATCH_SIZES[p.size] ? p.size : 'md';
    var none = !has(p.color);
    var check = p.selected && !none && size !== 'xs' ? h(Icon, { name: 'check', size: size === 'lg' ? 16 : 12 }) : null;
    var square = h('span', {
      className: cx('ap-swatch__colour', none && 'is-none'), 'aria-hidden': true,
      style: none ? undefined : { background: p.color, color: darkOn(p.color) ? 'var(--text, #151515)' : 'var(--panel, #ffffff)' }
    }, check);
    var text = has(p.label) || has(p.share) ? h('span', { className: 'ap-swatch__text' },
      has(p.label) ? h('span', { className: 'ap-swatch__label' }, p.label) : null,
      has(p.share) ? h('span', { className: 'ap-swatch__share' }, p.share) : null) : null;
    var cls = cx('ap-swatch', 'ap-swatch--' + size, p.selected && 'is-selected', p.onClick && 'is-pressable', p.className);
    if (p.onClick) {
      return h('button', { type: 'button', className: cls, onClick: p.onClick, title: p.title, 'aria-label': p['aria-label'], 'aria-pressed': p.selected === undefined ? undefined : !!p.selected }, square, text);
    }
    return h('span', { className: cls, title: p.title, role: has(p['aria-label']) ? 'img' : undefined, 'aria-label': p['aria-label'] }, square, text);
  }

  // A palette as one bar: each colour as wide as its share of the image. With onPick each band is a button that
  // searches by its colour. No colours: a dashed bar.
  function PaletteStrip(p) {
    var items = Array.isArray(p.colors) ? p.colors : [];
    var cls = cx('ap-strip', p.size === 'sm' && 'ap-strip--sm', !items.length && 'is-none', p.className);
    return h('div', { className: cls, role: p.onPick ? 'group' : 'img', 'aria-label': p['aria-label'] }, items.map(function (c, i) {
      var style = { flexGrow: Math.max(Number(c.share) || 0, 0.0001), background: c.hex };
      var own = { key: i, className: cx('ap-strip__band', p.onPick && 'is-pressable', c.hex === p.selected && 'is-selected'), style: style, title: c.title };
      if (!p.onPick) return h('span', own);
      return h('button', Object.assign(own, { type: 'button', 'aria-label': c.title || c.hex, onClick: function () { p.onPick(c.hex); } }));
    }));
  }

  // A picture's palette, the one way one is shown: at md the strip and each colour's code and share under it; at sm
  // the thin strip alone, under a tile. A press on a band or a code searches by its colour; a code's right click
  // opens its menu. No colours: the dashed strip and, at md, why.
  function Palette(p) {
    var items = Array.isArray(p.colors) ? p.colors : [];
    var size = p.size === 'sm' ? 'sm' : 'md';
    var strip = h(PaletteStrip, { colors: items, size: size, selected: p.selected, onPick: p.onPick, 'aria-label': p['aria-label'] });
    if (size === 'sm') return h('div', { className: cx('ap-palette', 'ap-palette--sm', p.className) }, strip);
    var under = null;
    if (items.length) {
      under = h('ul', { className: 'ap-palette__codes' }, items.map(function (c, i) {
        return h('li', {
          key: i, className: 'ap-palette__code',
          onContextMenu: p.onMenu ? function (e) { e.preventDefault(); p.onMenu(c.hex, e); } : undefined
        }, h(Swatch, { color: c.hex, size: 'sm', label: c.hex, share: c.shareText, title: c.title, onClick: p.onPick ? function () { p.onPick(c.hex); } : undefined }));
      }));
    } else if (has(p.empty)) {
      under = h('span', { className: 'ap-palette__empty' }, p.empty);
    }
    return h('div', { className: cx('ap-palette', p.className) }, strip, under);
  }

  function Tabs(p) {
    var items = list(p.items).map(function (t) { return typeof t === 'object' ? t : { value: t, label: t }; });
    var st = useValue(p.value, p.defaultValue !== undefined ? p.defaultValue : (items[0] && items[0].value), p.onChange);
    var base = React.useId();
    function idOf(i) { return base + 'tab' + i; }
    // The close button named by its tab: a function of the label, or one text with {name} in it.
    function closeName(label) {
      if (typeof p.closeLabel === 'function') return p.closeLabel(label);
      return (p.closeLabel || 'Close {name}').replace('{name}', label);
    }
    // A pinned tab named for a screen reader: a function of the label, or one text with {name} in it.
    function pinnedName(label) {
      if (typeof p.pinnedLabel === 'function') return p.pinnedLabel(label);
      return (p.pinnedLabel || '{name}, pinned').replace('{name}', label);
    }
    // A tab's menu is asked for at the pointer, or from the keys (the menu key, Shift+F10) at the tab's middle.
    function menuAt(t, e, at) { if (!p.onMenu) return; e.preventDefault(); p.onMenu(t.value, at, e); }
    function middle(el) { var r = el.getBoundingClientRect(); return { x: r.left + r.width / 2, y: r.top + r.height / 2 }; }
    // The tab list owns the tabs alone (aria-owns): the close and plus buttons sit in the strip, outside the list,
    // which may hold only tabs.
    // fit 'shrink': past the strip's width the tabs narrow and cut their labels, the full label as the tooltip.
    var shrink = p.fit === 'shrink';
    return h('div', { className: cx('ap-tabs', shrink && 'ap-tabs--shrink', p.className) },
      h('div', { className: 'ap-tabs__list', role: 'tablist', 'aria-label': p['aria-label'], 'aria-owns': items.map(function (_, i) { return idOf(i); }).join(' ') }),
      items.map(function (t, i) {
        var on = t.value === st[0];
        function close() { if (p.onClose && !t.pinned) p.onClose(t.value); }
        // A pinned tab has the pin before its name and no close button; a middle click does not close it.
        // Every other tab has its close button, hidden but holding its room until the tab is active, under the pointer or
        // holds the focus, so no tab moves; a middle click closes the tab, and its press does not start the scroll.
        return h('div', {
          key: t.value, className: cx('ap-tab', on && 'is-active', t.pinned && 'is-pinned', t.hovered && 'is-hover', t.focused && 'is-focus', t.over && 'ap-drop is-over'), role: 'presentation',
          onMouseDown: function (e) { if (e.button === 1) e.preventDefault(); },
          onAuxClick: function (e) { if (e.button === 1) { e.preventDefault(); close(); } },
          onContextMenu: function (e) { menuAt(t, e, { x: e.clientX, y: e.clientY }); }
        },
          h('button', {
            id: idOf(i), type: 'button', role: 'tab', 'aria-selected': on, className: 'ap-tab__label', 'aria-label': t.pinned ? pinnedName(t.label) : undefined,
            title: shrink && typeof t.label === 'string' ? t.label : undefined, onClick: function () { st[1](t.value); },
            onKeyDown: function (e) { if (e.key === 'ContextMenu' || (e.shiftKey && e.key === 'F10')) menuAt(t, e, middle(e.currentTarget)); }
          }, t.pinned ? h(Icon, { name: 'pin', size: 12, className: 'ap-tab__pin' }) : null, t.icon ? h(Icon, { name: t.icon, size: 12, className: 'ap-tab__icon' }) : null, t.label),
          t.pinned ? null : h('button', { type: 'button', className: 'ap-tab__x', 'aria-label': closeName(t.label), title: closeName(t.label), onClick: close }, h(Icon, { name: 'close', size: 10 })));
      }),
      h('button', { type: 'button', className: 'ap-tabs__new', 'aria-label': p.newLabel || 'New tab', onClick: p.onNew }, h(Icon, { name: 'plus' })));
  }

  function Breadcrumbs(p) {
    var items = list(p.items);
    var kids = [];
    items.forEach(function (label, i) {
      var last = i === items.length - 1;
      kids.push(h('button', { key: 'c' + i, type: 'button', className: cx('ap-crumb', last && 'is-current'), 'aria-current': last ? 'page' : undefined, onClick: function () { if (p.onNavigate) p.onNavigate(i); } }, label));
      if (!last) kids.push(h(Icon, { key: 's' + i, name: 'chevron-right', size: 12 }));
    });
    return h('nav', { className: cx('ap-crumbs', p.className), 'aria-label': p['aria-label'] || 'Folder path' }, kids,
      p.badge ? h('span', { className: 'ap-crumbs__badge' }, p.badge) : null);
  }

  function SidebarRow(p) {
    var level = parseFloat(p.level) || (p.nested ? 1 : 0);
    var press = p.press || {};
    return h('button', {
      type: 'button', onClick: p.onClick, onContextMenu: p.onContextMenu, title: p.title, 'aria-current': p.current ? 'page' : undefined,
      'aria-pressed': typeof p.pressed === 'boolean' ? p.pressed : undefined,
      'aria-describedby': press.describedBy, onKeyDown: press.onKeyDown, onMouseDown: press.onMouseDown, onAuxClick: press.onAuxClick,
      onDoubleClick: press.onDoubleClick, tabIndex: press.tabIndex, 'data-key': press.key,
      className: cx('ap-row', p.detail && 'ap-row--two', (p.current || p.pressed) && 'is-current', p.hovered && 'is-hover', p.muted && 'is-muted', (p.tint === 'cool' || p.tint === 'warm') && 'ap-row--' + p.tint, press['class'], p.className),
      style: level ? { paddingLeft: 10 + 16 * level } : undefined
    }, p.lead != null ? p.lead : (p.icon ? h(Icon, { name: p.icon }) : null),
      p.detail
        ? h('span', { className: 'ap-row__text' }, h('span', { className: 'ap-row__label' }, p.label || p.children), h('span', { className: 'ap-row__detail' }, p.detail))
        : h('span', { className: 'ap-row__label' }, p.label || p.children),
      p.note ? h('span', { className: 'ap-row__note' }, p.note) : null,
      has(p.count) ? h('span', { className: p.alert ? 'ap-badge ap-badge--alert' : 'ap-row__count' }, p.count) : null);
  }

  // An item with a submenu: the chevron, and the submenu beside it while open.
  function MenuParent(p) {
    var row = React.useRef(null);
    var o = p.item;
    function back() { p.onClose(); if (row.current) row.current.focus(); }
    return h('div', { role: 'none', className: 'ap-menu__parent' },
      h('button', {
        ref: row, type: 'button', role: 'menuitem', 'aria-haspopup': 'menu', 'aria-expanded': !!p.open, disabled: o.disabled,
        className: cx(o.active && 'is-active') || undefined,
        onMouseEnter: function () { if (!o.disabled) p.onOpen(false); },
        onClick: function () { p.onOpen(true); },
        onKeyDown: function (e) { if (e.key === 'ArrowRight' || e.key === 'Enter' || e.key === ' ') { e.preventDefault(); p.onOpen(true); } }
      }, h('span', null, o.label), h(Icon, { name: 'chevron-right' })),
      p.open ? h(Menu, { key: p.open.n, sub: true, items: o.items, autoFocus: p.open.focus, onSelect: p.onSelect, onClose: back, onBack: back, 'aria-label': o.label }) : null);
  }

  function Menu(p) {
    var items = list(p.items);
    var ref = React.useRef(null);
    var drawn = items.findIndex(function (it) { return !!(it && it.items && it.open); });
    var open = useState(drawn >= 0 ? { at: drawn, focus: false, n: 0 } : null);
    var placed = useState({ flipped: false, up: 0 });
    React.useEffect(function () {
      var first = p.autoFocus && ref.current ? ref.current.querySelector('button:not(:disabled)') : null;
      if (first) first.focus();
    }, []);
    React.useLayoutEffect(function () {
      if (!p.sub || !ref.current) return;
      // To the left when the right has no room, and up until the foot is in the window.
      var box = ref.current.getBoundingClientRect();
      var top = Math.max(8, Math.min(box.top, window.innerHeight - box.height - 8));
      placed[1]({ flipped: box.right > window.innerWidth, up: Math.min(0, top - box.top) });
    }, []);
    function show(i, focus) {
      open[1](function (now) {
        if (now && now.at === i && !focus) return now;
        return { at: i, focus: focus, n: now ? now.n + 1 : 0 };
      });
    }
    function onKey(e) {
      if (p.sub) e.stopPropagation();
      if (e.key === 'ArrowLeft' && p.onBack) { e.preventDefault(); p.onBack(); }
      else if (e.key === 'Escape' && p.onClose) { e.preventDefault(); p.onClose(); }
      // Tab leaves a menu as Escape does: closed, never left open behind the focus.
      else if (e.key === 'Tab' && p.onClose && !p.onBack) p.onClose();
    }
    return h('div', { ref: ref, className: cx('ap-menu', p.sub && 'ap-menu--sub', placed[0].flipped && 'is-flipped', p.className), style: placed[0].up < 0 ? { marginTop: placed[0].up } : undefined, role: 'menu', 'aria-label': p['aria-label'], onKeyDown: onKey },
      items.map(function (it, i) {
        if (it === '-' || (it && it.divider)) return h('hr', { key: i });
        var o = typeof it === 'string' ? { label: it } : it;
        if (o.items) {
          return h(MenuParent, {
            key: i, item: o, open: open[0] && open[0].at === i ? open[0] : null, onSelect: p.onSelect,
            onOpen: function (focus) { show(i, focus); }, onClose: function () { open[1](null); }
          });
        }
        // A choice among values says it is in force (menuitemradio), an on/off setting with toggle (menuitemcheckbox).
        var choice = typeof o.checked === 'boolean';
        return h('button', {
          key: i, type: 'button', role: choice ? (o.toggle ? 'menuitemcheckbox' : 'menuitemradio') : 'menuitem',
          'aria-checked': choice ? o.checked : undefined, disabled: o.disabled,
          className: cx((o.active || o.checked) && 'is-active', o.danger && 'is-danger', o.picture && 'ap-menu__pictured'), title: o.title,
          onMouseEnter: function () { open[1](null); },
          onClick: function () { if (p.onSelect) p.onSelect(o.value !== undefined ? o.value : o.label); }
        }, o.picture ? h(FaceCutout, Object.assign({ size: 20, shape: 'round' }, o.picture)) : null,
          o.swatch ? h(Swatch, { color: o.swatch, size: 'sm', label: o.label }) : h('span', null, o.label),
          // A greyed item's reason is words in mute, never a key.
          o.reason ? h('span', { className: 'ap-menu__reason' }, o.reason) : o.hint ? h('kbd', null, o.hint) : null);
      }));
  }

  // What floats over the screen and is not a menu: a short form, a list to tick, a few facts. A panel with the
  // menu's shadow; Escape or a press outside closes it, and the keys pressed in it stay in it.
  function Popover(p) {
    var ref = React.useRef(null);
    var corner = React.useState(null);
    var at = p.at;
    // At a point: under it, or with `above` its foot on it; moved as far as needed to be on screen whole.
    React.useLayoutEffect(function () {
      if (!at || !ref.current) return;
      var r = ref.current.getBoundingClientRect();
      function inside(v, size, room) { return Math.max(0, Math.min(v, room - size)); }
      corner[1]({ x: inside(at.x, r.width, window.innerWidth), y: inside(p.above ? at.y - r.height : at.y, r.height, window.innerHeight) });
    }, [at && at.x, at && at.y, p.above, p.width]);
    React.useEffect(function () {
      var first = p.autoFocus && ref.current ? ref.current.querySelector('button:not(:disabled),input,textarea,[tabindex="0"]') : null;
      if (first) first.focus();
    }, []);
    function onKeyDown(e) {
      e.stopPropagation();
      if (e.key === 'Escape' && p.onClose) { e.preventDefault(); p.onClose(); }
    }
    var style = has(p.width) ? { width: parseFloat(p.width) } : {};
    if (at) {
      var c = corner[0] || at;
      style = Object.assign(style, { position: 'fixed', left: c.x, top: c.y, zIndex: 'var(--layer-float, 10)' });
    }
    return h('div', { ref: ref, className: cx('ap-popover', p.className), role: 'dialog', 'aria-label': p['aria-label'] || p.title, style: style, onKeyDown: onKeyDown },
      has(p.title) ? h('div', { className: 'ap-popover__head' },
        h('span', { className: 'ap-popover__title' }, p.title),
        p.onClose || p.closable ? h(Button, { size: 'xs', variant: 'plain', icon: 'close', iconOnly: true, 'aria-label': p.closeLabel || 'Close', onClick: p.onClose }) : null) : null,
      h('div', { className: 'ap-popover__body' }, p.children),
      has(p.footer) ? h('div', { className: 'ap-popover__foot' }, p.footer) : null);
  }

  // A button that opens a Menu under itself, and closes it on a choice, Escape or a press outside. With a value it
  // looks like a Picker (the choice in a well); without, like a Button. The one way a screen opens a menu from a button.
  function MenuButton(p) {
    var st = useValue(p.open, !!p.defaultOpen, p.onOpenChange);
    var open = !!st[0];
    var ref = React.useRef(null);
    React.useEffect(function () {
      if (!open) return undefined;
      function away(e) { if (ref.current && !ref.current.contains(e.target)) st[1](false); }
      document.addEventListener('mousedown', away);
      document.addEventListener('contextmenu', away);
      return function () { document.removeEventListener('mousedown', away); document.removeEventListener('contextmenu', away); };
    }, [open]);
    function toggle() { st[1](!open); }
    function choose(v) { st[1](false); if (p.onSelect) p.onSelect(v); }
    var trigger = has(p.value)
      ? h('button', { type: 'button', className: cx('ap-picker', p.fill && 'ap-picker--fill', p.size === 'lg' && 'ap-picker--lg'), 'aria-haspopup': 'menu', 'aria-expanded': open, 'aria-label': p['aria-label'], title: has(p.title) ? p.title : p.value, disabled: p.disabled, onClick: toggle },
        has(p.label) ? h('span', { className: 'ap-picker__label' }, p.label) : null,
        h('span', { className: cx('ap-picker__value', p.mono && 'ap-mono') }, p.value),
        h(Icon, { name: 'chevron-down', size: 12 }))
      : h('button', {
        type: 'button', 'aria-haspopup': 'menu', 'aria-expanded': open, 'aria-label': p['aria-label'], title: p.title, disabled: p.disabled, onClick: toggle,
        className: cx('ap-btn', 'ap-btn--' + (p.variant || 'quiet'), p.size === 'sm' && 'ap-btn--sm', p.size === 'xs' && 'ap-btn--xs', p.iconOnly && 'ap-btn--icon')
      }, p.icon ? h(Icon, { name: p.icon }) : null, p.iconOnly ? null : p.label, p.iconOnly ? null : h(Icon, { name: 'chevron-down', size: 12 }));
    return h('span', { ref: ref, className: cx('ap-menubutton', p.align === 'end' && 'ap-menubutton--end', p.className) },
      trigger,
      open ? h('span', { className: 'ap-menubutton__menu' }, h(Menu, { items: p.items, onSelect: choose, onClose: function () { st[1](false); }, autoFocus: !p.defaultOpen && p.open === undefined, 'aria-label': p.menuLabel || p['aria-label'] || p.label })) : null);
  }

  var PICKER_COLUMNS = 6;
  function pickerStep(key, at, count) {
    if (key === 'Home') return 0;
    if (key === 'End') return count - 1;
    var by = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -PICKER_COLUMNS, ArrowDown: PICKER_COLUMNS }[key];
    if (!by) return undefined;
    return Math.max(0, Math.min(count - 1, at + by));
  }

  function IconPicker(p) {
    var icons = list(p.icons);
    var tints = Array.isArray(p.tints) ? p.tints : [];
    var tint = p.tint || 'ink';
    var reachable = icons.indexOf(p.value) >= 0 ? p.value : icons[0];
    var ref = React.useRef(null);
    React.useEffect(function () {
      var chosen = p.autoFocus && ref.current ? ref.current.querySelector('[aria-pressed="true"]') : null;
      if (chosen) chosen.focus();
    }, []);
    function onKeyDown(e) {
      if (e.key === 'Escape') { if (p.onClose) p.onClose(); return; }
      var stops = Array.prototype.slice.call(e.currentTarget.querySelectorAll('.ap-iconpick__grid button'));
      var at = stops.indexOf(e.target);
      var to = at < 0 ? undefined : pickerStep(e.key, at, stops.length);
      if (to === undefined) return;
      e.preventDefault();
      stops[to].focus();
    }
    return h('div', { ref: ref, className: cx('ap-iconpick', tint !== 'ink' && 'ap-iconpick--' + tint, p.className), role: 'group', 'aria-label': p['aria-label'], onKeyDown: onKeyDown },
      h('div', { className: 'ap-iconpick__grid' },
        icons.map(function (n) {
          var name = p.iconLabel ? p.iconLabel(n) : n;
          return h('button', { key: n, type: 'button', title: name, 'aria-label': name, 'aria-pressed': n === p.value, tabIndex: n === reachable ? 0 : -1, onClick: function () { if (p.onChange) p.onChange(n); } }, h(Icon, { name: n }));
        })),
      tints.length ? h('div', { className: 'ap-iconpick__tints' }, tints.map(function (t) {
        return h('button', { key: t.value, type: 'button', className: 'ap-iconpick__tint--' + t.value, title: t.label, 'aria-label': t.label, 'aria-pressed': t.value === tint, onClick: function () { if (p.onTint) p.onTint(t.value); } });
      })) : null);
  }

  // A picture fades in over motion-quick once it has loaded; one already decoded shows at once (board 110).
  function loaded(e) { e.currentTarget.setAttribute('data-loaded', ''); }
  function shown(el) { if (el && el.complete && el.naturalWidth) el.setAttribute('data-loaded', ''); }

  // Which animated tile the pointer plays (ADR 0068, board 150): one at a time, 300 ms after the pointer came over
  // it. While it is over none, a tile with `playing` plays: the cursor's.
  var TILE_PLAY_DELAY = 300;
  var tilePointed = null;
  var tileWatchers = [];
  function pointTile(key) {
    if (tilePointed === key) return;
    tilePointed = key;
    tileWatchers.slice().forEach(function (f) { f(); });
  }
  function useTilePlays(animation, playing) {
    var key = React.useRef({}).current;
    var timer = React.useRef(0);
    var tick = useState(0)[1];
    React.useEffect(function () {
      var f = function () { tick(function (n) { return n + 1; }); };
      tileWatchers.push(f);
      return function () {
        tileWatchers.splice(tileWatchers.indexOf(f), 1);
        clearTimeout(timer.current);
        if (tilePointed === key) pointTile(null);
      };
    }, []);
    var enter = function () { clearTimeout(timer.current); timer.current = setTimeout(function () { pointTile(key); }, TILE_PLAY_DELAY); };
    var leave = function () { clearTimeout(timer.current); if (tilePointed === key) pointTile(null); };
    var plays = !!animation && (tilePointed === key || (!!playing && tilePointed === null));
    return { plays: plays, own: animation ? { onMouseEnter: enter, onMouseLeave: leave } : {} };
  }

  function GridTile(p) {
    var state = p.state || 'default';
    var kind = has(p.kind) || has(p.icon);
    var flat = state === 'loading' || state === 'error' || kind;
    var anim = useTilePlays(flat || state === 'gone' ? undefined : p.animation, p.playing);
    var style = {};
    if (has(p.height)) style.height = parseFloat(p.height); else style.aspectRatio = p.ratio || '3 / 4';
    if (p.tone && !flat) style.background = p.tone;
    // The owner's turn (ADR 0042): the thumbnail drawn turned; a quarter turn fits the picture to the box.
    var turn = [90, 180, 270].indexOf(Number(p.turn)) >= 0 ? Number(p.turn) : 0;
    return h('div', Object.assign({ className: cx('ap-tile', 'ap-tile--' + state, p.suggested && 'ap-tile--suggested', p.stack && 'ap-tile--stack', kind && 'ap-tile--kind', turn && 'ap-tile--turn', turn % 180 && 'ap-tile--side', p.className), style: turn ? { '--tile-turn': turn + 'deg' } : undefined, title: p.title, onDoubleClick: p.onDblClick }, anim.own),
      h('div', { className: 'ap-tile__img', style: style },
        p.src && !flat ? h('img', { src: p.src, alt: p.alt || '', ref: shown, onLoad: loaded, onError: p.onPictureError }) : null,
        anim.plays ? h('img', { className: 'ap-tile__anim', src: p.animation, alt: '', ref: shown, onLoad: loaded, onError: p.onAnimationError }) : null,
        flat ? null : p.children,
        // A tick at the top left of the picture (Review, Tag match, boards 109, 134): its clicks are kept from the tile's.
        p.tick ? h('span', { className: 'ap-tile__tick', onClickCapture: p.tick.onTick }, h(Checkbox, { onPicture: true, checked: !!p.tick.checked, 'aria-label': p.tick.label, onChange: p.tick.onChange })) : null,
        state === 'error' ? h('span', null, p.reason || 'No preview') : null,
        state === 'gone' && has(p.reason) ? h('span', { className: 'ap-tile__gone' }, p.reason) : null,
        state !== 'error' && has(p.icon) ? h('img', { className: 'ap-tile__icon', src: p.icon, alt: '', onError: p.onIconError }) : null,
        state !== 'error' && has(p.kind) ? h('span', { className: 'ap-mono' }, p.kind) : null,
        p.badge || has(p.tags) ? h('div', { className: 'ap-tile__foot' }, p.badge ? h('span', { className: 'ap-tile__badge' }, p.badge) : null, has(p.tags) ? h('div', { className: 'ap-tile__tags' }, p.tags) : null) : null,
        // A folded group (board 128): its count at the top left, a press of its own; the stack's edges come from the class.
        p.stack ? h('span', { className: 'ap-tile__stack', onMouseDown: function (e) { e.stopPropagation(); }, onClick: function (e) { e.stopPropagation(); }, onDoubleClick: function (e) { e.stopPropagation(); } }, p.stack) : null,
        has(p.medium) && !flat ? h('span', { className: 'ap-tile__medium' }, h(MediumBadge, { state: p.mediumState, stateLabel: p.mediumStateLabel, title: p.mediumTitle }, p.medium)) : null,
        p.corner || p.action ? h('span', {
          className: cx('ap-tile__corner', p.cornerShown && 'is-shown'),
          onMouseDown: function (e) { e.stopPropagation(); },
          onClick: function (e) { e.stopPropagation(); },
          onDoubleClick: function (e) { e.stopPropagation(); },
          onKeyDown: function (e) { if (e.key === 'Enter' || e.key === ' ') e.stopPropagation(); }
        }, p.action ? h('span', { className: 'ap-tile__action' }, p.action) : null, p.corner) : null),
      p.name ? h('span', { className: 'ap-tile__name' }, p.name) : null,
      p.label ? h('span', { className: 'ap-tile__label' }, p.label) : null);
  }

  function FolderTile(p) {
    var own = p.onClick ? { type: 'button', onClick: p.onClick } : {};
    return h(p.onClick ? 'button' : 'div', Object.assign({ className: cx('ap-folder', p.selected && 'is-selected', p.cut && 'is-cut', p.className), title: p.title }, own),
      h('svg', { width: 22, height: 18, viewBox: '0 0 22 18', fill: 'none', stroke: 'currentColor', strokeWidth: 1.5, strokeLinejoin: 'round', 'aria-hidden': true }, h('path', { d: 'M1 3h7l2 2h11v12H1z' })),
      h('span', { className: 'ap-folder__text' }, h('span', { className: 'ap-folder__name' }, p.name || p.children), has(p.count) ? h('span', { className: 'ap-mono ap-folder__count' }, p.count) : null));
  }

  // A row of tiles of one height that scrolls sideways: the viewer's strip, a sequence's strip and film. The one shown is
  // chosen (a selected GridTile) and kept in view by scrolling the strip itself; Left and Right from a tile move along
  // it. items are GridTile props (name or alt names the button) unless renderTile draws them; current is the index.
  function Strip(p) {
    var items = list(p.items);
    var box = React.useRef(null);
    var st = useValue(p.current !== undefined ? Number(p.current) : undefined, Number(p.defaultCurrent) || 0, p.onShow);
    var at = st[0];
    React.useEffect(function () {
      var el = box.current && box.current.querySelector('.ap-film__thumb[aria-current=true]');
      if (!el) return;
      var b = box.current.getBoundingClientRect(), r = el.getBoundingClientRect();
      if (r.left < b.left) box.current.scrollLeft -= b.left - r.left;
      else if (r.right > b.right) box.current.scrollLeft += r.right - b.right;
    }, [at, items.length]);
    function onKeyDown(e, from) {
      var next = e.key === 'ArrowLeft' ? from - 1 : e.key === 'ArrowRight' ? from + 1 : -1;
      if (next < 0 || next >= items.length) return;
      e.preventDefault();
      e.stopPropagation();
      st[1](next);
      var b = box.current && box.current.querySelectorAll('.ap-film__thumb')[next];
      if (b) b.focus();
    }
    return h('div', { ref: box, className: cx('ap-film', p.centred && 'ap-film--centred', p.className), role: 'group', 'aria-label': p['aria-label'] },
      items.map(function (it, i) {
        var current = i === at;
        return h('button', { key: it.key != null ? it.key : i, type: 'button', className: 'ap-film__thumb', 'aria-label': it.name || it.alt, 'aria-current': current, onClick: function () { st[1](i); }, onKeyDown: function (e) { onKeyDown(e, i); } },
          p.renderTile ? p.renderTile(it, current) : h(GridTile, Object.assign({ ratio: '1 / 1' }, it, { name: undefined, state: current ? 'selected' : it.state })));
      }));
  }

  // One header cell: a button when the column sorts the table; the column the table is in the order of has the arrow,
  // before the words in a column set at the end.
  function headCell(o, i, end) {
    var dir = o.sort ? h(Icon, { key: 'd', name: 'arrow-up', size: 12, className: cx('ap-lrow__dir', o.sort === 'descending' && 'is-down') }) : null;
    var label = end ? [dir, h(React.Fragment, { key: 't' }, o.text)] : [h(React.Fragment, { key: 't' }, o.text), dir];
    return h('span', { key: i, role: 'columnheader', 'aria-sort': o.sort, className: cx(o.mono && 'ap-mono', end && 'is-end') },
      o.onClick ? h('button', { type: 'button', className: cx('ap-lrow__sort', o.focused && 'ap-focus'), onClick: o.onClick }, label) : label);
  }

  // One row of a table, as ListRow and Table draw it; cols, when given, are the Table's columns.
  // lines 2 (a number, or "2" as a board's attribute gives it) draws a row of two lines, row-tall high.
  // Given drop, a body row is a DropTarget (edge inside): the tag manager's rows take files dropped on a tag (board 104).
  function rowOf(p, cols, attrs) {
    var cells = list(p.cells);
    var drop = !p.header && p.drop;
    return h('div', Object.assign({
      className: cx('ap-lrow', p.header && 'is-header', p.selected && 'is-selected', p.muted && 'is-muted', !p.header && p.tone && 'ap-lrow--' + p.tone, !p.header && p.wrap && 'ap-lrow--wrap', !p.header && p.lines == 2 && 'ap-lrow--two', drop && 'ap-drop', drop && drop.over && 'is-over', p.className),
      style: { gridTemplateColumns: p.columns || 'minmax(0, 3fr) minmax(0, 1fr) minmax(0, 1fr)' }, role: 'row'
    }, drop ? dropHandlers(drop) : null, attrs), cells.map(function (c, i) {
      var o = typeof c === 'string' || typeof c === 'number' ? { text: c } : (c || { text: '' });
      var col = (cols && cols[i]) || {};
      var end = (o.align || col.align) === 'end';
      if (p.header) return headCell(o, i, end);
      // A cell's words as a press of their own (a count that opens Review): its clicks and keys stay in it.
      var text = o.onClick ? h('button', {
        type: 'button', className: 'ap-lrow__press', 'aria-label': o.pressLabel, title: o.pressLabel,
        onClick: function (e) { e.stopPropagation(); o.onClick(); },
        onDoubleClick: function (e) { e.stopPropagation(); },
        onKeyDown: function (e) { if (e.key === 'Enter' || e.key === ' ') e.stopPropagation(); }
      }, o.text) : o.text;
      return h('span', { key: i, role: p.grid ? 'gridcell' : 'cell', className: cx((o.mono || col.mono) && 'ap-mono', o.tone && 'ap-lrow__cell--' + o.tone, p.lines == 2 && o.lines == 2 && 'ap-lrow__cell--two', end && 'is-end') }, text);
    }));
  }

  function ListRow(p) {
    return rowOf(p, null, null);
  }

  // One table: a header whose columns sort, rows to choose and open from the keyboard, numbers at the right, an empty
  // state, and a header that stays on top. The screen sorts the rows; the table draws them as ListRows.
  function tableTracks(cols) {
    return cols.map(function (c, i) { return has(c.width) ? c.width : i === 0 ? 'minmax(0, 2fr)' : 'minmax(0, 1fr)'; }).join(' ');
  }
  function nextSort(col, sort) {
    if (sort && sort.key === col.key) return sort.dir === 'descending' ? 'ascending' : 'descending';
    return col.first || 'ascending';
  }
  function tableStep(key, at, n, page) {
    if (key === 'Home') return 0;
    if (key === 'End') return n - 1;
    if (key === 'ArrowDown') return Math.min(n - 1, at + 1);
    if (key === 'ArrowUp') return Math.max(0, at - 1);
    if (key === 'PageDown') return Math.min(n - 1, Math.max(at, 0) + page);
    if (key === 'PageUp') return Math.max(0, at - page);
    return -1;
  }
  // The rows one Page Up or Page Down moves: as many as the box that scrolls shows, less one, at least one.
  function tablePage(table) {
    var row = table && table.querySelector('.ap-table__body .ap-lrow');
    if (!row || !row.offsetHeight) return 1;
    var box = table;
    while (box && box.scrollHeight <= box.clientHeight) box = box.parentElement;
    var seen = box ? box.clientHeight : window.innerHeight;
    return Math.max(1, Math.floor(seen / row.offsetHeight) - 1);
  }
  // Keys in the rows, as Windows Explorer has them. Up, Down, Page Up, Page Down, Home and End move the choice and the
  // focus; with Ctrl they move the focus only. Space chooses the focused row; Ctrl+Space picks or unpicks it beside the
  // others. Enter opens it; the menu key or Shift+F10 opens its menu.
  function Table(p) {
    var cols = Array.isArray(p.columns) ? p.columns : [];
    var rows = Array.isArray(p.rows) ? p.rows : [];
    var sort = p.sort && p.sort.key !== undefined ? p.sort : null;
    var st = useValue(p.chosen, p.defaultChosen);
    var fo = useState(null);
    var box = React.useRef(null);
    var body = React.useRef(null);
    var tracks = tableTracks(cols);
    var keys = rows.map(function (r, i) { return has(r.key) ? r.key : i; });
    var at = keys.indexOf(st[0]);
    var held = fo[0] !== null ? keys.indexOf(fo[0]) : -1;
    var cur = held >= 0 ? held : at;
    var grid = p.chosen !== undefined || p.defaultChosen !== undefined || !!p.onChoose || !!p.onOpen;
    var grouped = rows.some(function (r) { return r && r.group; });
    var win = useTableWindow(p, box, rows.length, grouped);
    var head = cols.map(function (c) {
      var o = { text: c.label, align: c.align, sort: sort && sort.key === c.key ? sort.dir : undefined, focused: p.focusedColumn === c.key };
      if (c.sortable) o.onClick = function () { if (p.onSort) p.onSort(c.key, nextSort(c, sort)); };
      return o;
    });
    // how: 'press' for a click, 'key' for the keys
    function choose(key, extend, how) {
      if (!extend) st[1](key);
      if (p.onChoose) p.onChoose(key, extend, how);
    }
    function pick(key, extend, how) {
      fo[1](extend ? key : null);
      choose(key, extend, how);
    }
    function focusRow(to) {
      var el = body.current && body.current.querySelector('[data-row="' + to + '"]');
      if (el) el.focus();
      else win.reveal(to);
    }
    function onKeyDown(e) {
      if (e.altKey || e.metaKey) return;
      if (cur >= 0 && (e.key === 'ContextMenu' || (e.shiftKey && e.key === 'F10'))) { e.preventDefault(); if (p.onContextMenu) p.onContextMenu(keys[cur], e); return; }
      if (e.key === ' ' && cur >= 0) { e.preventDefault(); pick(keys[cur], e.ctrlKey, 'key'); return; }
      if (e.key === 'Enter' && cur >= 0 && !e.ctrlKey) { e.preventDefault(); if (p.onOpen) p.onOpen(keys[cur]); return; }
      // Escape unpicks every row of a table that picks several; when something was picked, the key goes no further.
      if (e.key === 'Escape' && !e.ctrlKey && !e.shiftKey && p.onClear) { if (p.onClear()) { e.preventDefault(); e.stopPropagation(); } return; }
      var to = keys.length ? tableStep(e.key, cur, keys.length, win.on ? win.page : tablePage(box.current)) : -1;
      if (to < 0) return;
      e.preventDefault();
      if (e.ctrlKey) fo[1](keys[to]); else { fo[1](null); choose(keys[to], false, 'key'); }
      win.keep(to);
      focusRow(to);
    }
    var drawn = rows.slice(win.first, win.last).map(function (r, j) {
      var i = win.first + j, key = keys[i], chosen = i === at;
      return rowOf({ cells: r.cells, columns: tracks, selected: chosen || r.selected, muted: r.muted, tone: r.tone, drop: r.drop, wrap: p.wrap && !win.on, lines: p.lines, grid: grid,
        className: cx(p.hovered !== undefined && p.hovered === key && 'is-hover', p.focused !== undefined && p.focused === key && 'is-focus') }, cols, {
        key: String(key), 'data-row': i, tabIndex: (cur < 0 ? i === 0 : i === cur) ? 0 : -1,
        'aria-selected': grid ? !!(chosen || r.selected) : undefined,
        'aria-rowindex': win.on ? i + 2 : undefined,
        onClick: function (e) { pick(key, !!(e && e.ctrlKey), 'press'); },
        onDoubleClick: function () { if (p.onOpen) p.onOpen(key); },
        onContextMenu: p.onContextMenu ? function (e) { p.onContextMenu(key, e); } : undefined
      });
    });
    // Rows with a group: a level 4 Heading with its count or note before each run of one group.
    var runs = [];
    if (grouped) rows.forEach(function (r, i) {
      var g = r.group || null, last = runs[runs.length - 1];
      if (last && (last.g && last.g.key) === (g && g.key)) last.rows.push(drawn[i]);
      else runs.push({ g: g, start: i, rows: [drawn[i]] });
    });
    var shown = grouped ? runs.map(function (run) {
      return h('div', { key: (run.g ? run.g.key : '') + ':' + run.start, className: 'ap-table__group', role: 'rowgroup', 'aria-label': run.g ? run.g.title : undefined },
        run.g ? h(Heading, { level: 4, sticky: true, title: run.g.title, count: run.g.count, note: run.g.note }) : null, run.rows);
    }) : drawn;
    var ghosts = has(p.loading) ? Math.min(Number(p.loading) || 0, 10) : -1;
    var waiting = ghosts >= 0 && !rows.length ? h('div', { className: 'ap-table__loading', 'aria-hidden': true }, Array.from({ length: ghosts }, function (_, i) {
      return h('div', { key: i, className: 'ap-table__ghost' });
    })) : null;
    var empty = waiting ? waiting : !rows.length && p.empty ? h(EmptyState, { plain: true, title: p.empty.title, action: p.empty.action, onAction: p.onEmptyAction }, p.empty.body) : null;
    return h('div', {
      ref: box, className: cx('ap-table', p.sticky && 'ap-table--sticky', has(p.maxHeight) && 'ap-table--scroll', win.on && 'ap-table--virtual', p.className),
      role: grid ? 'grid' : 'table', 'aria-label': p['aria-label'], 'aria-busy': waiting ? true : undefined, 'aria-rowcount': win.on ? rows.length + 1 : undefined,
      style: has(p.maxHeight) ? { maxHeight: parseFloat(p.maxHeight) } : undefined, onScroll: win.on ? win.onScroll : undefined
    },
      rowOf({ header: true, cells: head, columns: tracks }, cols, win.on ? { 'aria-rowindex': 1 } : null),
      h('div', { ref: body, className: cx('ap-table__body', win.on && 'ap-table__body--virtual'), role: grouped ? undefined : 'rowgroup', onKeyDown: onKeyDown, style: win.on && rows.length ? win.room : undefined }, rows.length ? shown : empty));
  }

  // The window of a virtual table: which rows show in its box, the room the others keep, the rows one Page Up moves,
  // and the scroll that brings a row moved to by the keys into view. A table that is not virtual draws every row.
  function useTableWindow(p, box, n, grouped) {
    var on = !!p.virtual && !grouped;
    var rowH = parseFloat(p.rowHeight) || (p.lines == 2 ? 56 : 32);
    var top = useState(0);
    var seen = useState(has(p.maxHeight) ? parseFloat(p.maxHeight) : 320);
    var want = React.useRef(-1);
    React.useEffect(function () {
      var el = box.current;
      if (!on || !el) return undefined;
      function measure() { if (el.clientHeight) seen[1](el.clientHeight); }
      measure();
      if (typeof ResizeObserver === 'undefined') return undefined;
      var ro = new ResizeObserver(measure);
      ro.observe(el);
      return function () { ro.disconnect(); };
    }, [on]);
    React.useEffect(function () {
      if (want.current < 0 || !box.current) return;
      var el = box.current.querySelector('[data-row="' + want.current + '"]');
      want.current = -1;
      if (el) el.focus();
    });
    if (!on) return { on: false, first: 0, last: n, keep: function () {}, reveal: function () {} };
    var shownRows = Math.ceil(seen[0] / rowH);
    var first = Math.max(0, Math.floor(top[0] / rowH) - 4);
    var last = Math.min(n, first + shownRows + 8);
    return {
      on: true, first: first, last: last, page: Math.max(1, shownRows - 2),
      room: { height: n * rowH, paddingTop: first * rowH },
      onScroll: function (e) { top[1](e.currentTarget.scrollTop); },
      // The row at index i in view under the sticky header: the box scrolls as little as it can.
      keep: function (i) {
        var el = box.current;
        if (!el) return;
        var y = i * rowH, bottom = el.scrollTop + el.clientHeight - rowH;
        if (y < el.scrollTop) el.scrollTop = y;
        else if (y + rowH > bottom) el.scrollTop = y + 2 * rowH - el.clientHeight;
        top[1](el.scrollTop);
      },
      reveal: function (i) { want.current = i; }
    };
  }

  // The ranges of text to mark: each cut to the text, empty ones dropped, in order, overlapping or touching ones joined.
  function markRanges(marks, n) {
    var cut = function (v) { return Math.max(0, Math.min(n, Math.floor(Number(v)))); };
    var rs = (Array.isArray(marks) ? marks : []).map(function (m) { return [cut(m && m.start), cut(m && m.end)]; })
      .filter(function (r) { return r[1] > r[0]; }).sort(function (a, b) { return a[0] - b[0]; });
    var out = [];
    rs.forEach(function (r) { var last = out[out.length - 1]; if (last && r[0] <= last[1]) last[1] = Math.max(last[1], r[1]); else out.push(r); });
    return out;
  }

  // Text with ranges marked. The text is only ever a text node, never markup.
  function Marked(p) {
    var text = has(p.text) ? String(p.text) : '';
    var parts = [], at = 0;
    markRanges(p.marks, text.length).forEach(function (r, i) {
      if (r[0] > at) parts.push(text.slice(at, r[0]));
      parts.push(h('mark', { key: i, className: 'ap-mark' }, text.slice(r[0], r[1])));
      at = r[1];
    });
    if (at < text.length) parts.push(text.slice(at));
    return h('span', { className: cx('ap-marked', p.className) }, parts);
  }

  function Progress(p) {
    var max = parseFloat(p.max) || 100;
    var going = p.value === undefined || p.value === null;
    var val = parseFloat(p.value) || 0;
    var pct = Math.max(0, Math.min(100, (val / max) * 100));
    return h('div', { className: cx('ap-progress', p.tone === 'warn' && 'ap-progress--warn', going && 'ap-progress--going', p.className) },
      h('div', { className: 'ap-progress__track', role: 'progressbar', 'aria-valuenow': going ? undefined : val, 'aria-valuemin': 0, 'aria-valuemax': going ? undefined : max, 'aria-busy': going ? 'true' : undefined, 'aria-label': p['aria-label'] || p.label || p.children },
        h('i', { style: going ? null : { width: pct + '%' } })),
      p.label || p.children ? h('span', { className: 'ap-progress__label' }, p.label || p.children) : null);
  }

  function Prose(p) {
    return h(p.as === 'p' ? 'p' : 'div', { className: cx('ap-prose', p.variant === 'reading' && 'ap-prose--reading', p.muted && 'ap-prose--muted', p.className) }, p.children);
  }

  function Banner(p) {
    return h('div', { className: cx('ap-banner', p.tone && p.tone !== 'info' && 'ap-banner--' + p.tone, p.className), role: p.tone === 'danger' ? 'alert' : 'status' },
      h('span', { className: 'ap-banner__text' }, p.title ? h('strong', null, p.title + ' ') : null, p.children),
      p.action ? h(Button, Object.assign({ size: 'sm', variant: p.primary ? 'primary' : 'quiet' }, p.actionState, { onClick: p.onAction }), p.action) : null,
      p.onClose && (!p.tone || p.tone === 'info') ? h('span', { className: 'ap-banner__close' }, h(Button, { size: 'xs', variant: 'plain', icon: 'close', iconOnly: true, 'aria-label': p.closeLabel, title: p.closeLabel, onClick: p.onClose })) : null);
  }

  // The buttons that do not fit go, in order, into More at the bar's end; the last (Clear) always stays.
  // The app measures the room (ResizeObserver); a board says how many moved with `overflow`.
  function SelectionBar(p) {
    var kids = React.Children.toArray(p.children);
    var n = Math.min(Number(p.overflow) || 0, Math.max(kids.length - 1, 0));
    var cut = kids.length - 1 - n;
    var over = n > 0 ? kids.slice(cut, kids.length - 1) : [];
    var more = n > 0 ? h('span', { className: 'ap-selbar__more' }, h(MenuButton, {
      label: p.moreLabel || 'More', size: 'sm', variant: 'plain', align: 'end', defaultOpen: !!p.moreOpen, onSelect: function () {},
      items: over.map(function (k, i) { return { value: i, label: String(k.props && k.props.children), disabled: !!(k.props && k.props.disabled), hint: (k.props && k.props.title) || undefined }; })
    })) : null;
    return h('div', { className: cx('ap-selbar', p.className), role: 'toolbar', 'aria-label': p['aria-label'] || 'Selection' },
      h('span', { className: 'ap-selbar__summary' }, p.summary),
      p.detail ? h('span', { className: 'ap-mono' }, p.detail) : null,
      h('span', { className: 'ap-selbar__actions' }, n > 0 ? kids.slice(0, cut) : kids.slice(0, -1), kids.slice(-1), more));
  }

  // What just happened, in one line, with at most two actions (Undo, Show the result) and a close button.
  // It leaves by itself (onTimeout) after 6 s, or 10 s with an action, or 30 s with long (the undo of a step of many
  // files, board 172); the pointer over it holds it; a failure stays.
  var TOAST_MS = 6000, TOAST_ACTION_MS = 10000, TOAST_LONG_MS = 30000;
  function Toast(p) {
    var actions = Array.isArray(p.actions) ? p.actions.slice(0, 2) : (p.action ? [{ label: p.action, onClick: p.onAction }] : []);
    var held = useState(false);
    var lasts = p.tone === 'danger' ? 0 : p.long ? TOAST_LONG_MS : (actions.length ? TOAST_ACTION_MS : TOAST_MS);
    React.useEffect(function () {
      if (!p.onTimeout || !lasts || held[0]) return undefined;
      var timer = setTimeout(p.onTimeout, lasts);
      return function () { clearTimeout(timer); };
    }, [p.onTimeout, lasts, held[0]]);
    return h('div', { className: cx('ap-toast', p.tone === 'danger' && 'ap-toast--danger', p.className), role: p.tone === 'danger' ? 'alert' : 'status', onMouseEnter: function () { held[1](true); }, onMouseLeave: function () { held[1](false); } },
      h('span', { className: 'ap-toast__text' }, p.children, has(p.from) ? h('span', { className: 'ap-toast__from' }, ' · ' + p.from) : null),
      actions.map(function (a, i) {
        return h('button', { key: i, type: 'button', className: 'ap-toast__action', title: a.title, onClick: a.onClick }, a.label,
          (Array.isArray(a.keys) ? a.keys : []).map(function (k) { return h('span', { key: k, className: 'ap-toast__key', 'aria-hidden': true }, k); }));
      }),
      p.onClose || p.closable ? h('button', { type: 'button', className: 'ap-toast__close', 'aria-label': p.closeLabel || 'Close', onClick: p.onClose }, h(Icon, { name: 'close', size: 12 })) : null);
  }

  // The one place toasts appear: bottom centre of the window, newest at the bottom, at most three.
  function ToastHost(p) {
    var kids = React.Children.toArray(p.children).slice(-3);
    return h('div', { className: cx('ap-toasts', p.inline && 'ap-toasts--inline', p.className), 'aria-live': 'polite' }, kids);
  }

  function Dialog(p) {
    var wide = has(p.width);
    return h('div', { className: cx('ap-dialog', wide && 'ap-dialog--wide', p.className), role: 'dialog', 'aria-modal': true, 'aria-label': p.title, style: wide ? { width: parseFloat(p.width) } : undefined, onKeyDown: function (e) { if (e.key === 'Escape' && p.onClose) p.onClose(); } },
      h('span', { className: 'ap-dialog__title' }, p.title),
      p.children ? h('div', { className: 'ap-dialog__body' }, p.children) : null,
      h('div', { className: 'ap-dialog__actions' },
        has(p.secondary) || has(p.from) || has(p.help) ? h('div', { className: 'ap-dialog__start' },
          has(p.secondary) ? h(Button, { onClick: p.onSecondary }, p.secondary) : null,
          has(p.from) ? h('span', { className: 'ap-dialog__from' }, p.from) : null,
          has(p.help) ? h(Button, { variant: 'plain', size: 'xs', icon: 'help', className: 'ap-dialog__help', onClick: p.onHelp }, p.help) : null) : null,
        p.cancel === false || p.cancel === 'none' ? null : h(Button, { onClick: p.onCancel }, p.cancel || 'Cancel'),
        p.confirm ? h(Button, { variant: 'primary', disabled: p.confirmDisabled, reason: p.confirmReason, busy: p.confirmBusy, onClick: p.onConfirm }, p.confirm) : null));
  }

  function EmptyState(p) {
    return h('div', { className: cx('ap-empty', p.plain && 'ap-empty--plain', p.className) },
      p.icon ? h(Icon, { name: p.icon, size: 24 }) : null,
      h('span', { className: 'ap-empty__title' }, p.title),
      p.children ? h('span', { className: 'ap-empty__body' }, p.children) : null,
      p.action ? h(Button, Object.assign({ size: 'sm' }, p.actionState, { onClick: p.onAction }), p.action) : null);
  }

  // A section that folds: a folding Heading (level 2 by default, 3 in a sidebar) and its body, drawn only while open.
  // At level 3, look 'panel' drops the sidebar's indent: a group inside a panel or a dialog.
  // Given drop, the whole section is a DropTarget (its edge inside), such as the sidebar's Pinned.
  function Disclosure(p) {
    var st = useValue(p.open, !!p.defaultOpen, p.onToggle);
    var open = !!st[0];
    var drop = p.drop && typeof p.drop === 'object' ? p.drop : null;
    return h('section', Object.assign({ className: cx('ap-disclosure', Number(p.level) === 3 && p.look !== 'panel' && 'ap-disclosure--l3', open && 'is-open', drop && 'ap-drop', drop && drop.over && 'is-over', p.className) }, dropHandlers(drop)),
      h(Heading, { level: p.level || 2, title: p.title, meta: p.meta, count: p.count, summary: p.summary, action: p.action, onAction: p.onAction, end: p.end, toggleLabel: p.toggleLabel, open: open, onToggle: function (v) { st[1](v); } }),
      open && p.children ? h('div', { className: 'ap-disclosure__body' }, p.children) : null);
  }

  // One heading, four levels. 1: the title of a tab's page. 2: what a panel shows, with a few words, a count and a line
  // or two under it. 3: the label over a group of a sidebar or a panel. 4: the header over a group of items in a grid
  // or a list, with a line under it. Any level folds: given open, defaultOpen or onToggle, the chevron and the title
  // are one button carrying aria-expanded; the screen draws the group only while it is open.
  function Heading(p) {
    var level = Math.min(Math.max(Number(p.level) || 2, 1), 4);
    var st = useValue(p.open, p.defaultOpen, p.onToggle);
    var fold = p.open !== undefined || p.defaultOpen !== undefined || !!p.onToggle;
    var open = st[0] !== false;
    var small = level >= 3;
    var press = !fold && !!p.onClick;
    var label = fold ? h('button', { type: 'button', className: 'ap-heading__fold', 'aria-expanded': open, title: p.toggleLabel, onClick: function () { st[1](!open); } },
      h(Icon, { name: open ? 'chevron-down' : 'chevron-right', size: small ? 12 : 16 }), h('span', null, p.title)) : p.title;
    // A pressed heading draws no action or end: a control inside its button.
    var end = (has(p.note) || (fold && !open && has(p.summary)) || (!press && (p.action || p.end))) ? h('span', { key: 'e', className: 'ap-heading__end' },
      has(p.note) ? h('span', { className: 'ap-heading__note' }, p.note) : null,
      fold && !open && has(p.summary) ? h('span', { className: 'ap-heading__summary' }, p.summary) : null,
      press ? null : p.end || null,
      !press && p.action ? h(Button, { size: small ? 'xs' : 'sm', variant: small ? 'plain' : 'quiet', onClick: p.onAction }, p.action) : null) : null;
    var line = h('div', { className: 'ap-heading__line' },
      h(press ? 'span' : 'h' + level, { className: 'ap-heading__title' }, label),
      has(p.meta) ? h('span', { className: 'ap-heading__meta' }, p.meta) : null,
      has(p.count) ? h('span', { className: level === 4 ? 'ap-badge ap-badge--count' : 'ap-heading__count' }, p.count) : null,
      end);
    var cls = cx('ap-heading', 'ap-heading--l' + level, p.flush && level === 3 && 'ap-heading--flush', fold && 'ap-heading--fold', fold && !open && 'is-closed', p.sticky && 'ap-heading--sticky', press && 'ap-heading--button', p.oneLine && 'ap-heading--oneline', p.className);
    var body = has(p.children) ? h('p', { className: 'ap-heading__body' }, p.children) : null;
    if (press) return h('button', { type: 'button', className: cls, title: p.tooltip, onClick: p.onClick }, line, body);
    return h('div', { className: cls, title: p.tooltip }, line, body);
  }

  function PropertyValue(p) {
    var ref = React.useRef(null);
    var shown = useState(false);
    var over = useState(false);
    var clamped = has(p.clamp) && !shown[0];
    React.useEffect(function () {
      var el = ref.current;
      over[1](!!(clamped && el && el.scrollHeight > el.clientHeight + 1));
    }, [clamped, p.value]);
    return h('dd', { className: cx(p.mono && 'ap-mono') },
      h('span', { ref: ref, className: cx('ap-props__value', clamped && 'is-clamped'), style: clamped ? { WebkitLineClamp: parseFloat(p.clamp) } : undefined }, p.value),
      over[0] && p.moreLabel ? h(Button, { variant: 'plain', size: 'xs', onClick: function () { shown[1](true); } }, p.moreLabel) : null);
  }

  function PropertyList(p) {
    var items = Array.isArray(p.items) ? p.items : [];
    return h('dl', { className: cx('ap-props', p.className) }, items.map(function (it, i) {
      return h('div', { key: i, className: 'ap-props__row' },
        h('dt', null, it.label),
        h(PropertyValue, { value: it.value, mono: it.mono, clamp: it.clamp, moreLabel: p.moreLabel || 'Show all' }));
    }));
  }

  // What a tag goes with on the files: a label, a row per related tag with the files they share, and "and N more".
  // A row's 40px cut-out before the name: a face of the picture (board 147), a FaceCutout. Beside the name, so it says nothing itself.
  function relPicture(pic) {
    return h(FaceCutout, { src: pic.src, place: pic.place, tone: pic.tone, turn: pic.turn, icon: pic.icon });
  }
  // A row's words and count: a button that opens the files with both, or plain words (is-static) where nothing opens, as Review's Shows.
  function relPress(p, it, i, words) {
    var cls = cx('ap-rel__row', it.picture && 'ap-rel__row--picture', !p.onOpen && 'is-static');
    var inner = [it.picture ? h(React.Fragment, { key: 'p' }, relPicture(it.picture)) : null,
      it.picture ? h('span', { key: 't', className: 'ap-rel__text' }, words) : h(React.Fragment, { key: 't' }, words),
      has(it.count) ? h('span', { key: 'c', className: 'ap-rel__count' }, it.count) : null];
    if (!p.onOpen) return h('span', { className: cls }, inner);
    return h('button', { type: 'button', className: cls, onClick: function () { p.onOpen(i); } }, inner);
  }
  function relRow(p, it, i) {
    var words = [h('span', { key: 'n', className: 'ap-rel__name' }, it.name),
      has(it.detail) ? h('span', { key: 'd', className: 'ap-rel__detail' }, it.detail) : null];
    var active = p.onActive ? function () { p.onActive(i); } : undefined;
    return h('li', { key: i, className: cx('ap-rel__item', (has(it.action) || has(it.decline)) && 'ap-rel__item--action', p.active === i && 'is-active'), onMouseEnter: active, onFocus: active },
      relPress(p, it, i, words),
      has(it.action) ? h(Button, { size: 'sm', onClick: p.onAction ? function () { p.onAction(i); } : undefined }, it.action) : null,
      has(it.decline) ? h(Button, { size: 'sm', variant: 'plain', onClick: p.onDecline ? function () { p.onDecline(i); } : undefined }, it.decline) : null);
  }
  function RelationList(p) {
    var items = Array.isArray(p.items) ? p.items : [];
    var left = p.onActive ? function () { p.onActive(null); } : undefined;
    return h('div', { className: cx('ap-rel', p.className) },
      has(p.title) ? h('span', { className: 'ap-rel__title' }, p.title) : null,
      items.length ? h('ul', { className: 'ap-rel__list', onMouseLeave: left, onBlur: left }, items.map(function (it, i) { return relRow(p, it, i); })) : (has(p.empty) ? h('span', { className: 'ap-rel__empty' }, p.empty) : null),
      p.moreLabel ? h(Button, { size: 'xs', variant: 'plain', onClick: p.onMore }, p.moreLabel) : null);
  }

  // One download: its name and sizes, its state in words, a bar while it runs, pause and resume, or one button.
  var DOWNLOAD_TONE = { waiting: 'idle', downloading: 'idle', paused: 'warn', checking: 'idle', done: 'ok', failed: 'danger' };
  function DownloadRow(p) {
    var state = DOWNLOAD_TONE[p.state] ? p.state : 'waiting';
    var bar = has(p.value) && (state === 'downloading' || state === 'paused' || state === 'checking');
    var toggle = state === 'downloading' && p.pauseLabel ? h(Button, { size: 'sm', icon: 'pause', onClick: p.onPause }, p.pauseLabel)
      : state === 'paused' && p.resumeLabel ? h(Button, { size: 'sm', icon: 'download', onClick: p.onResume }, p.resumeLabel) : null;
    return h('div', { className: cx('ap-download', 'ap-download--' + state, p.ground === 'panel' && 'ap-download--panel', p.className) },
      h('div', { className: 'ap-download__line' },
        h('span', { className: 'ap-download__name' }, p.name),
        has(p.mark) ? h('span', { className: 'ap-download__mark' }, p.mark) : null,
        has(p.detail) ? h('span', { className: 'ap-download__detail' }, p.detail) : null,
        has(p.status) ? h(Status, { tone: DOWNLOAD_TONE[state] }, p.status) : null,
        toggle || p.action ? h('span', { className: 'ap-download__actions' }, toggle,
          p.action ? h(Button, { size: 'sm', variant: p.primary ? 'primary' : 'quiet', onClick: p.onAction }, p.action) : null) : null),
      bar ? h(Progress, { value: p.value, max: p.max, tone: state === 'paused' ? 'warn' : 'accent', label: p.progress, 'aria-label': p.progress || p.name }) : null,
      has(p.children) ? h('div', { className: 'ap-download__body' }, p.children) : null);
  }

  // One kind of background work on the Queue: its name, its state as a Status (why it waits, or since when), a count,
  // a bar while it has a total, what it does now, and its own buttons. Paused by the owner and failed stand out.
  var JOB_TONE = { working: 'ok', waiting: 'idle', held: 'warn', paused: 'warn', failed: 'danger', idle: 'idle' };
  var JOB_ICON = { paused: 'pause', failed: 'alert' };
  function JobCard(p) {
    var state = JOB_TONE[p.state] ? p.state : 'idle';
    var bar = has(p.value) && has(p.max) && state !== 'idle' && state !== 'failed';
    var acts = Array.isArray(p.actions) ? p.actions : [];
    return h('section', { className: cx('ap-job', 'ap-job--' + state, p.className), 'aria-label': p.name },
      h('div', { className: 'ap-job__line' },
        h('span', { className: 'ap-job__name' }, p.name),
        has(p.detail) ? h('span', { className: 'ap-job__detail' }, p.detail) : null,
        acts.length ? h('span', { className: 'ap-job__actions' }, acts.map(function (a, i) {
          return h(Button, { key: i, size: 'sm', variant: a.variant || 'quiet', icon: a.icon, pressed: a.pressed, title: a.title, onClick: a.onClick }, a.label);
        })) : null),
      h('div', { className: 'ap-job__line' },
        h(Status, { tone: JOB_TONE[state], icon: JOB_ICON[state], detail: p.reason }, p.status),
        has(p.count) ? h('span', { className: 'ap-job__count' }, p.count) : null),
      bar ? h(Progress, { value: p.value, max: p.max, tone: state === 'working' ? 'accent' : 'warn', 'aria-label': p.name }) : null,
      has(p.now) ? h('span', { className: 'ap-job__now' }, p.now) : null,
      has(p.children) ? h('div', { className: 'ap-job__body' }, p.children) : null);
  }

  // The handlers a drop target takes, as given.
  function dropHandlers(d) {
    if (!d) return {};
    return { onDragEnter: d.onDragEnter, onDragOver: d.onDragOver, onDragLeave: d.onDragLeave, onDrop: d.onDrop };
  }

  // Where a drag can be let go: a dashed outline in `text` while something it takes is over it. One look for every
  // drop: a folder, a tab, a tree line, the search field, a sidebar section, an area that waits for a file.
  // edge 'inside' draws the outline within the element (rows, tiles, tabs), 'outside' 2px beyond it (a field, a
  // button), 'area' is a dashed box that waits for a drop and darkens under one. veil covers it with what the drop does.
  function DropTarget(p) {
    var edge = p.edge === 'outside' || p.edge === 'area' ? p.edge : 'inside';
    var veil = has(p.veil);
    return h(p.as === 'span' || p.as === 'main' ? p.as : 'div', Object.assign({ className: cx('ap-droptarget', 'ap-drop', 'ap-drop--' + edge, veil && 'ap-drop--veil', p.over && 'is-over', p.className) }, dropHandlers(p)),
      p.children,
      veil && p.over ? h('div', { className: 'ap-drop__veil' },
        h('span', { className: 'ap-drop__what' }, p.veil),
        has(p.how) ? h('span', { className: 'ap-drop__how' }, p.how) : null) : null);
  }

  // The label by the pointer while something is dragged: what the drop there does, in a whole sentence with the
  // count, and under it in mute the key that changes it or why some are left out; over a place that will not take
  // the drag, why. Given x and y it follows the pointer, 16px right of and below it, over everything; without, it is
  // drawn in place, for a still board.
  function DragHint(p) {
    var at = typeof p.x === 'number' && typeof p.y === 'number';
    return h('div', { className: cx('ap-draghint', at && 'ap-draghint--at', p.className), role: 'status', style: at ? { left: p.x + 16, top: p.y + 16 } : undefined },
      h('span', { className: 'ap-draghint__what' }, p.what),
      has(p.how) ? h('span', { className: 'ap-draghint__how' }, p.how) : null);
  }

  // What a tool tab shows in place of its content: loading, nothing to show yet, or what it needs first (a model, a
  // supported graphics card, a switch in Settings). One look and one place in every tab.
  var TAB_STATES = { loading: 1, empty: 1, needs: 1 };
  function TabState(p) {
    var state = TAB_STATES[p.state] ? p.state : 'loading';
    if (state === 'loading') {
      return h('div', { className: cx('ap-tabstate', 'ap-tabstate--loading', p.className), role: 'status' }, h(Status, null, p.title));
    }
    return h('div', { className: cx('ap-tabstate', 'ap-tabstate--' + state, p.className) },
      h(EmptyState, { plain: true, icon: has(p.icon) ? p.icon : state === 'needs' ? 'lock' : undefined, title: p.title, action: p.action, onAction: p.onAction }, p.children));
  }

  // A tab's content could not be loaded: a `danger` Banner saying what, why and Try again. The same in every tab;
  // in place of the content when nothing was loaded, above it when only the reload failed.
  function LoadFailed(p) {
    return h(Banner, { tone: 'danger', title: p.title, action: p.action, onAction: p.onAction, className: cx('ap-loadfailed', p.className) }, p.children);
  }

  // The terms of a download: the licence's name, a plain line, the source, a warning note, the links, and the text when open.
  function LicenceBlock(p) {
    var links = p.readLabel || p.cardLabel;
    return h('section', { className: cx('ap-licence', p.plain && 'ap-licence--plain', p.className), 'aria-label': p.name },
      h('div', { className: 'ap-licence__line' },
        has(p.name) ? h('span', { className: 'ap-licence__name' }, p.name) : null,
        has(p.licence) ? h('span', { className: 'ap-licence__id' }, p.licence) : null,
        has(p.note) ? h(Status, { tone: 'warn' }, p.note) : null,
        has(p.accepted) ? h(Status, { tone: 'ok' }, p.accepted) : null),
      has(p.summary) ? h('p', { className: 'ap-licence__summary' }, p.summary) : null,
      has(p.source) ? h('span', { className: 'ap-licence__source' }, p.source) : null,
      links ? h('div', { className: 'ap-licence__links' },
        p.readLabel ? h(Button, { size: 'xs', variant: 'plain', expanded: !!p.open, onClick: p.onRead }, p.readLabel) : null,
        p.cardLabel ? h(Button, { size: 'xs', variant: 'plain', onClick: p.onCard }, p.cardLabel) : null) : null,
      p.open && has(p.children) ? h('pre', { className: 'ap-licence__text', tabIndex: 0 }, p.children) : null);
  }

  // A failure of a form or a dialog as a whole, above its buttons: the alert mark in danger and the words, read at once.
  // One field's failure is its Field's error; a panel's is a Banner or LoadFailed.
  function InlineError(p) {
    if (!has(p.children)) return null;
    return h('p', { className: cx('ap-inline-error', p.className), role: 'alert' },
      h(Icon, { name: 'alert', size: 16 }),
      h('span', { className: 'ap-inline-error__text' }, p.children),
      p.action ? h(Button, { size: 'xs', variant: 'plain', onClick: p.onAction }, p.action) : null);
  }

  // The keys a screen answers to: each hint its key Badges, then what it does in mute.
  function KeyHints(p) {
    var items = Array.isArray(p.items) ? p.items : [];
    var table = p.layout === 'table';
    return h('ul', { className: cx('ap-keys', p.layout === 'column' && 'ap-keys--column', table && 'ap-keys--table', p.className), 'aria-label': p['aria-label'] },
      items.map(function (it, i) {
        var keys = Array.isArray(it.keys) ? it.keys : list(it.keys);
        var or = table && has(p.or) && !it.chord;
        var caps = h('span', { key: 'k', className: 'ap-keys__keys' }, keys.map(function (k, j) {
          var cap = h(Badge, { key: j, variant: 'key' }, k);
          return or && j > 0 ? [h('span', { key: 'o' + j, className: 'ap-keys__or' }, p.or), cap] : cap;
        }));
        var text = h('span', { key: 't', className: table ? 'ap-keys__text' : undefined }, it.text);
        return h('li', { key: i, className: 'ap-keys__item' }, table ? [text, caps] : [caps, text]);
      }));
  }

  // A list the owner puts in order: drag a row (the drop line shows where it goes) or Ctrl+Shift+Up and Down on it; the
  // focus goes with the row. The screen stores the order through onMove(key, to).
  function ReorderList(p) {
    var items = Array.isArray(p.items) ? p.items : [];
    var drag = useState(null);
    var line = useState(null);
    var box = React.useRef(null);
    var follow = React.useRef(null);
    var hint = React.useId();
    var at = p.dropAt !== undefined ? Number(p.dropAt) : line[0];
    React.useEffect(function () {
      if (follow.current === null || !box.current) return;
      var i = items.findIndex(function (it) { return it.key === follow.current; });
      follow.current = null;
      var el = box.current.querySelectorAll('.ap-reorder__press')[i];
      if (el) el.focus();
    });
    function move(i, to) {
      if (to < 0 || to >= items.length || to === i || !p.onMove) return;
      p.onMove(items[i].key, to);
    }
    function onKeyDown(e, i) {
      if (!e.ctrlKey || !e.shiftKey || e.altKey) return;
      var to = e.key === 'ArrowUp' ? i - 1 : e.key === 'ArrowDown' ? i + 1 : -1;
      if (to < 0 || to >= items.length) return;
      e.preventDefault();
      follow.current = items[i].key;
      move(i, to);
    }
    function onDragOver(e, i) {
      if (drag[0] === null) return;
      e.preventDefault();
      var r = e.currentTarget.getBoundingClientRect();
      line[1](e.clientY > r.top + r.height / 2 ? i + 1 : i);
    }
    function end() { drag[1](null); line[1](null); }
    function onDrop(e) {
      e.preventDefault();
      var from = drag[0], to = line[0];
      end();
      if (from !== null && to !== null) move(from, to > from ? to - 1 : to);
    }
    function remove(it) {
      return h(Button, { size: 'xs', variant: 'plain', icon: 'close', iconOnly: true, 'aria-label': (p.removeLabel || 'Remove {name}').replace('{name}', it.label), title: (p.removeLabel || 'Remove {name}').replace('{name}', it.label), onClick: function () { p.onRemove(it.key); } });
    }
    var rows = [];
    items.forEach(function (it, i) {
      if (at === i) rows.push(h('li', { key: '|line', className: 'ap-drop-line', 'aria-hidden': true }));
      var dr = it.drop || null;
      var mine = function () { return drag[0] !== null; };
      rows.push(h('li', Object.assign({}, dr && dr.files ? dr.files : {}, {
        key: it.key, className: cx('ap-reorder__row', !p.onMove && 'is-fixed', dr && 'ap-drop', dr && dr.over && 'is-over', (drag[0] === i || (p.dragging !== undefined && p.dragging === it.key)) && 'is-dragged'), draggable: !!p.onMove,
        onDragStart: p.onMove ? function (e) { drag[1](i); if (e.dataTransfer) { e.dataTransfer.effectAllowed = 'move'; e.dataTransfer.setData('text/plain', String(it.label)); } } : undefined,
        onDragOver: function (e) { if (mine()) onDragOver(e, i); else if (dr && dr.onDragOver) dr.onDragOver(e); },
        onDragLeave: function (e) { if (!mine() && dr && dr.onDragLeave) dr.onDragLeave(e); },
        onDrop: function (e) { if (mine()) onDrop(e); else if (dr && dr.onDrop) dr.onDrop(e); }, onDragEnd: end
      }),
        h('button', { type: 'button', className: cx('ap-reorder__press', (it.current || it.pressed) && 'is-current', it.muted && 'is-muted', it.tint && 'ap-reorder__press--' + it.tint),
          title: it.title, 'aria-current': it.current ? 'page' : undefined, 'aria-pressed': it.pressed === undefined ? undefined : !!it.pressed, 'aria-describedby': has(p.moveHint) ? hint : undefined,
          onKeyDown: function (e) { onKeyDown(e, i); }, onClick: p.onPress ? function (e) { p.onPress(it.key, e); } : undefined,
          onContextMenu: p.onContextMenu ? function (e) { p.onContextMenu(it.key, e); } : undefined,
          onAuxClick: p.onMiddleClick ? function (e) { if (e.button === 1) p.onMiddleClick(it.key); } : undefined },
          it.face ? h(FaceCutout, { size: 20, shape: 'round', src: it.face.src, place: it.face.place, tone: it.face.tone, turn: it.face.turn, icon: it.face.icon }) : has(it.icon) ? h(Icon, { name: it.icon }) : null,
          h('span', { className: 'ap-reorder__label' }, it.label),
          has(it.note) ? h('span', { className: 'ap-reorder__note' }, it.note) : null,
          has(it.count) ? h('span', { className: it.alert ? 'ap-badge ap-badge--alert' : 'ap-mono ap-reorder__count' }, it.count) : null),
        it.end ? h('span', { className: 'ap-reorder__end' }, it.end) : null,
        p.onRemove ? remove(it) : null));
    });
    if (items.length && at === items.length) rows.push(h('li', { key: '|line', className: 'ap-drop-line', 'aria-hidden': true }));
    return h('div', { ref: box, className: cx('ap-reorder', p.className) },
      items.length ? h('ul', { className: 'ap-reorder__list', 'aria-label': p['aria-label'] }, rows) : has(p.empty) ? h('span', { className: 'ap-reorder__empty' }, p.empty) : null,
      items.length && has(p.moveHint) ? h('span', { id: hint, className: 'ap-reorder__hint' }, p.moveHint) : null);
  }

  // A raised box inside a panel holding one thing: its title (a level 3 Heading, flush), what it holds, its actions.
  // Level 2: a card that is a part of a page (a purpose on Models), its title a level 2 Heading with its lead under it.
  function Card(p) {
    var two = Number(p.level) === 2;
    var head = has(p.title) ? h(Heading, { level: two ? 2 : 3, flush: !two, title: p.title, note: p.note, end: p.end }, two && has(p.lead) ? p.lead : undefined) : null;
    var kids = [head].concat(React.Children.toArray(p.children));
    if (p.actions) kids.push(h('div', { key: 'actions', className: 'ap-card__actions' }, p.actions));
    return h.apply(null, ['section', { className: cx('ap-card', two && 'ap-card--l2', p.className), 'aria-label': has(p.title) ? undefined : p['aria-label'] }].concat(kids));
  }

  // Facts side by side, each in a raised box: a label over its value, a note under it.
  function Facts(p) {
    var items = Array.isArray(p.items) ? p.items : [];
    // columns: at most that many, fewer where a column would be narrower than column-xs.
    var cols = Number(p.columns) || 0;
    var tracks = 'repeat(auto-fit, minmax(max(var(--column-xs, 160px), calc((100% - ' + (cols - 1) + ' * var(--space-2, 8px)) / ' + cols + ')), 1fr))';
    // rows: one fact a row, for facts that are sentences; columns does not apply.
    return h('dl', { className: cx('ap-facts', p.rows && 'ap-facts--rows', p.className), style: cols && !p.rows ? { gridTemplateColumns: tracks } : undefined },
      items.map(function (it, i) {
        return h('div', { key: i, className: 'ap-fact' },
          h('dt', null, it.label),
          h('dd', { className: cx(it.mono && 'ap-mono', it.tone && 'ap-fact__value--' + it.tone) }, it.value),
          has(it.note) ? h('dd', { className: 'ap-fact__note' }, it.note) : null);
      }));
  }

  // Text to copy as it is: a path, a command, a client's settings. Mono on `raised`, kept whole, with one Copy
  // button that says Copied for two seconds. The screen copies (Go writes the clipboard); the snippet only shows.
  function Snippet(p) {
    var s = useState(false);
    var copied = p.copied !== undefined ? p.copied : s[0];
    function copy() {
      if (p.onCopy) p.onCopy();
      if (p.copied === undefined) { s[1](true); setTimeout(function () { s[1](false); }, 2000); }
    }
    return h('div', { className: cx('ap-snippet', p.className) },
      has(p.label) ? h('span', { className: 'ap-snippet__label' }, p.label) : null,
      h('div', { className: 'ap-snippet__well' },
        h('pre', { className: cx('ap-snippet__text', 'ap-ring-inset'), tabIndex: 0, 'aria-label': p.label || p['aria-label'] }, p.children),
        h(Button, { size: 'xs', variant: 'quiet', icon: copied ? 'check' : undefined, onClick: copy, className: 'ap-snippet__copy' },
          copied ? (p.copiedLabel || 'Copied') : (p.copyLabel || 'Copy'))));
  }

  // The guide and the site (boards 138 to 145) ----------------------------------------------------------------------

  // A long text to read: the guide's articles in the app and on the web, the site's pages of words. Its head (where
  // it sits, the title, the lead, a line of facts) and its body at the reading measure; the body's headings, lists,
  // code and key Badges take the article's own type, so a screen writes plain markup inside it.
  function Article(p) {
    return h('article', { className: cx('ap-article', p.className), 'aria-label': p['aria-label'] },
      h('header', { className: 'ap-article__head' },
        has(p.kicker) ? h('span', { className: 'ap-article__kicker' }, p.kicker) : null,
        h('h1', { className: 'ap-article__title' }, p.title),
        has(p.lead) ? h('p', { className: 'ap-article__lead' }, p.lead) : null,
        has(p.meta) ? h('span', { className: 'ap-article__meta' }, p.meta) : null),
      h('div', { className: 'ap-article__body' }, p.children),
      p.end ? h('footer', { className: 'ap-article__end' }, p.end) : null);
  }

  var CALLOUT_ICON = { note: 'info', tip: 'sparkle', caution: 'alert' };
  // A box beside the text of an article: a note, a tip or a caution, its kind said in a word as well as by the icon.
  function Callout(p) {
    var tone = CALLOUT_ICON[p.tone] ? p.tone : 'note';
    return h('aside', { className: cx('ap-callout', 'ap-callout--' + tone, p.className), role: 'note' },
      h(Icon, { name: CALLOUT_ICON[tone] }),
      h('div', { className: 'ap-callout__text' },
        h('span', { className: 'ap-callout__label' }, p.label || tone),
        has(p.title) ? h('span', { className: 'ap-callout__title' }, p.title) : null,
        h('div', { className: 'ap-callout__body' }, p.children)));
  }

  // A picture of the app in an article or on the site: a framed screen with numbered marks and a caption under it.
  // The screen is an image of the app (src), the children (a board's own components, shown at zoom) or, while there
  // is neither, a placeholder tone.
  function Figure(p) {
    var marks = Array.isArray(p.marks) ? p.marks : [];
    var zoom = parseFloat(p.zoom) || 1;
    var inner = has(p.src) ? h('img', { src: p.src, alt: p.alt, width: p.width, height: p.height, loading: 'lazy' })
      : p.children ? h('div', { className: 'ap-figure__screen', style: zoom !== 1 ? { zoom: zoom } : undefined }, p.children)
      : h('div', { className: 'ap-figure__blank', style: { background: p.tone || 'var(--thumb-cool, #6b7f93)' } });
    return h('figure', { className: cx('ap-figure', p.frame === 'plain' && 'ap-figure--plain', p.className) },
      h('div', { className: 'ap-figure__frame', role: has(p.src) ? undefined : 'img', 'aria-label': has(p.src) ? undefined : p.alt, style: has(p.ratio) ? { aspectRatio: p.ratio } : undefined },
        inner,
        marks.map(function (m, i) {
          return h('span', { key: i, className: 'ap-figure__mark', style: { left: m.x + '%', top: m.y + '%' }, 'aria-hidden': true }, m.n || i + 1);
        })),
      has(p.caption) ? h('figcaption', { className: 'ap-figure__caption' }, p.caption) : null);
  }

  // The foot of an article: the one before and the one after, each its word (Previous, Next) over its title.
  function PageNav(p) {
    function side(it, which, on) {
      if (!it) return h('span', { key: which });
      return h('button', { key: which, type: 'button', className: cx('ap-pagenav__link', 'ap-pagenav__link--' + which), onClick: on },
        h(Icon, { name: which === 'prev' ? 'chevron-left' : 'chevron-right' }),
        h('span', { className: 'ap-pagenav__words' }, h('span', { className: 'ap-pagenav__label' }, it.label), h('span', { className: 'ap-pagenav__title' }, it.title)));
    }
    return h('nav', { className: cx('ap-pagenav', p.className), 'aria-label': p['aria-label'] }, side(p.prev, 'prev', p.onPrev), side(p.next, 'next', p.onNext));
  }

  // The app's mark, the loupe over pixel tiles (design/icons/07-loupe-pixel.svg): a 16 by 16 grid of whole units,
  // drawn crisp. On a dark ground the two paper tiles lose their stone edge (07-loupe-pixel-on-dark.svg).
  var MARK_LIGHT = [[1,1,3,3,'#b9b0a4'],[5,1,3,3,'#b9b0a4'],[6,2,1,1,'#f3efe8'],[9,1,3,3,'#b9b0a4'],[1,5,3,3,'#b9b0a4'],[2,6,1,1,'#f3efe8'],[5,5,3,3,'#b9b0a4'],[1,9,3,3,'#b9b0a4']];
  var MARK_DARK = [[1,1,3,3,'#b9b0a4'],[5,1,3,3,'#f3efe8'],[9,1,3,3,'#b9b0a4'],[1,5,3,3,'#f3efe8'],[5,5,3,3,'#b9b0a4'],[1,9,3,3,'#b9b0a4']];
  var MARK_LOUPE = [[8,8,5,5,'#f0b35a'],[7,7,7,1,'#34495e'],[7,13,7,1,'#34495e'],[7,8,1,5,'#34495e'],[13,8,1,5,'#34495e'],[14,14,2,2,'#34495e']];
  function AppMark(p) {
    var units = (p.ground === 'dark' ? MARK_DARK : MARK_LIGHT).concat(MARK_LOUPE);
    return h.apply(null, ['svg', { className: 'ap-appmark', viewBox: '0 0 16 16', shapeRendering: 'crispEdges', width: '100%', height: '100%', 'aria-hidden': true, focusable: 'false' }]
      .concat(units.map(function (u, i) { return h('rect', { key: i, x: u[0], y: u[1], width: u[2], height: u[3], fill: u[4] }); })));
  }

  // The app's name and mark, wherever the product names itself: the mark (the app icon, 07) at a whole multiple of
  // its 16 px grid, 32 px or 48 px at lg, and the name, smidja explorer (lower case, in every language) unless the screen gives one.
  function Wordmark(p) {
    var size = p.size === 'lg' || p.size === 'xs' ? p.size : '';
    return h('span', { className: cx('ap-wordmark', size && 'ap-wordmark--' + size, p.className), title: p.title },
      h('span', { className: 'ap-wordmark__mark', 'aria-hidden': true }, p.mark || h(AppMark, { ground: p.ground })),
      h('span', { className: 'ap-wordmark__name' }, p.name || 'smidja explorer'));
  }

  // The window's top, drawn in place of the system's title bar (ADR 0022, board 180): in the window one row, the mark
  // (brand mark, the name its tooltip), the tabs, the empty part that drags the window (at least caption-drag), the
  // window's own items at the right end of an area at least caption-end wide, and minimise, maximise and close at the
  // size Windows draws them. Without tabs, a bar of its own with the tabs under it (option A, dropped). The empty parts
  // and the name carry the caption mark (--wails-non-client-region), the three buttons theirs; the mark alone does not,
  // so its tooltip shows. Maximised, the middle button is Restore, its face two boxes.
  var TITLE_BUTTONS = [['minimise', 'ap-titlebar__btn--min', 16], ['maximise', 'ap-titlebar__btn--max', 16], ['close', 'ap-titlebar__btn--close', 12]];
  function TitleBar(p) {
    var brand = p.brand === 'mark' || p.brand === 'none' ? p.brand : 'name';
    var name = p.name || 'smidja explorer';
    var labels = { minimise: p.minimiseLabel || 'Minimise', maximise: p.maximised ? (p.restoreLabel || 'Restore') : (p.maximiseLabel || 'Maximise'), close: p.closeLabel || 'Close' };
    var calls = { minimise: p.onMinimise, maximise: p.onMaximise, close: p.onClose };
    var mark = brand === 'mark'
      ? h('span', { className: 'ap-wordmark ap-wordmark--xs', title: name }, h('span', { className: 'ap-wordmark__mark', role: 'img', 'aria-label': name }, h(AppMark, { ground: p.ground })))
      : h(Wordmark, { size: 'xs', name: name, ground: p.ground });
    return h('header', { className: cx('ap-titlebar', p.tabs != null && 'ap-titlebar--tabs', p.className), 'aria-label': p['aria-label'] },
      brand === 'none' ? null : h('span', { className: cx('ap-titlebar__brand', 'ap-titlebar__brand--' + brand) }, mark),
      p.tabs != null ? h('span', { className: 'ap-titlebar__tabs' }, p.tabs) : null,
      h('span', { className: 'ap-titlebar__drag' }),
      p.children != null ? h('span', { className: 'ap-titlebar__end' }, h('span', { className: 'ap-titlebar__fill' }), p.children) : null,
      h('span', { className: 'ap-titlebar__buttons' }, TITLE_BUTTONS.map(function (b) {
        return h('button', { key: b[0], type: 'button', className: cx('ap-titlebar__btn', b[1], p.hovered === b[0] && 'is-hover'), 'aria-label': labels[b[0]], onClick: calls[b[0]] },
          h(Icon, { name: b[0] === 'maximise' && p.maximised ? 'restore' : b[0], size: b[2] }));
      })));
  }

  // The site's top bar: the wordmark, the pages, the other language, and Download. Narrow, the pages fold into a
  // menu button and open under the bar.
  function SiteHeader(p) {
    var links = Array.isArray(p.links) ? p.links : [];
    var st = useValue(p.open, false, p.onToggle);
    var nav = h('nav', { className: 'ap-site-head__nav', 'aria-label': p.navLabel }, links.map(function (l, i) {
      return h('a', { key: i, href: l.href || '#', className: cx('ap-site-head__link', l.current && 'is-current'), 'aria-current': l.current ? 'page' : undefined }, l.label);
    }));
    return h('header', { className: cx('ap-site-head', p.narrow && 'ap-site-head--narrow', p.narrow && st[0] && 'is-open', p.className) },
      h('div', { className: 'ap-site-head__bar' },
        p.wordmark,
        p.narrow ? null : nav,
        h('span', { className: 'ap-site-head__end' },
          has(p.languageLabel) ? h('a', { href: p.languageHref || '#', className: 'ap-site-head__link', lang: p.languageLang }, p.languageLabel) : null,
          has(p.downloadLabel) && !p.narrow ? h(Button, { variant: 'primary', icon: 'download', onClick: p.onDownload }, p.downloadLabel) : null,
          p.narrow ? h(Button, { variant: 'plain', icon: st[0] ? 'close' : 'menu', iconOnly: true, 'aria-label': p.menuLabel, onClick: function () { st[1](!st[0]); } }) : null)),
      p.narrow && st[0] ? nav : null);
  }

  // The site's foot: columns of links under their labels, then one line (the licence, the language).
  function SiteFooter(p) {
    var cols = Array.isArray(p.columns) ? p.columns : [];
    return h('footer', { className: cx('ap-site-foot', p.className) },
      h('div', { className: 'ap-site-foot__cols' },
        p.wordmark ? h('div', { className: 'ap-site-foot__col' }, p.wordmark, has(p.about) ? h('p', { className: 'ap-site-foot__about' }, p.about) : null) : null,
        cols.map(function (c, i) {
          return h('div', { key: i, className: 'ap-site-foot__col' },
            h('span', { className: 'ap-site-foot__label' }, c.title),
            h('ul', null, list(c.links).map(function (l, j) { return h('li', { key: j }, h('a', { href: '#' }, l)); })));
        })),
      has(p.note) ? h('div', { className: 'ap-site-foot__note' }, p.note) : null);
  }

  // A feature's words, beside its figure in a FeatureBlock and over it in one of FeatureTiles.
  function FeatureWords(p) {
    var hero = p.hero;
    var points = list(p.points);
    return h('div', { className: 'ap-feature__words' },
      has(p.kicker) ? h('span', { className: 'ap-feature__kicker' }, p.kicker) : null,
      h(hero ? 'h1' : 'h2', { className: 'ap-feature__title' }, p.title),
      has(p.children) ? h('div', { className: 'ap-feature__text' }, p.children) : null,
      points.length ? h('ul', { className: cx('ap-feature__points', p.lit != null && p.lit >= 0 && 'has-lit') }, points.map(function (t, i) { return h('li', { key: i, className: i === p.lit ? 'is-lit' : undefined }, h(Icon, { name: 'check' }), h('span', null, t)); })) : null,
      p.actions ? h('div', { className: 'ap-feature__actions' }, p.actions) : null);
  }
  // One feature on the site: a few words and their points beside a Figure, the side chosen; under the narrow
  // breakpoint the figure goes under the words. Level hero is the home page's first block: the hero type and actions.
  function FeatureBlock(p) {
    var hero = p.level === 'hero';
    var words = h(FeatureWords, { hero: hero, kicker: p.kicker, title: p.title, points: p.points, lit: p.lit, actions: p.actions }, p.children);
    return h('section', { className: cx('ap-feature', hero && 'ap-feature--hero', p.side === 'start' && 'ap-feature--start', p.stacked && 'ap-feature--stacked', p.className) },
      words, p.figure ? h('div', { className: 'ap-feature__figure' }, p.figure) : null);
  }

  // The one way to download the app: the accent fill, the download icon, what it is over its version and size.
  function DownloadButton(p) {
    return h('a', { href: p.href || '#', className: cx('ap-dlbutton', p.size === 'md' && 'ap-dlbutton--md', p.className), onClick: p.onClick },
      h(Icon, { name: 'download', size: p.size === 'md' ? 16 : 20 }),
      h('span', { className: 'ap-dlbutton__words' }, h('span', { className: 'ap-dlbutton__label' }, p.label), has(p.detail) ? h('span', { className: 'ap-dlbutton__detail' }, p.detail) : null));
  }

  // A mark on a picture: a box round a face, placed by fractions of the picture inside a positioned element that has
  // the picture's box (it takes the viewer's transform; the box knows nothing of zoom or turn). Four looks: yours (a
  // full line and the name), suggested (dashed, the name and its score), none (thin, no words), unread (thin and
  // dotted, never pressed). A button with onClick, else a picture's mark. With move, a box the owner drags and sizes
  // (the square of a tag's picture, board 231): focusable, a slider to a screen reader, its place read out in words.
  var FACE_LOOKS = { yours: 1, suggested: 1, none: 1, unread: 1 };
  function facePart(v) { return +((Number(v) || 0) * 100).toFixed(4) + '%'; }
  function FaceBox(p) {
    var look = FACE_LOOKS[p.look] ? p.look : 'none';
    var press = !!p.onClick && look !== 'unread';
    var named = (look === 'yours' || look === 'suggested') && has(p.label);
    var mv = p.move;
    if (mv) {
      return h('div', {
        className: cx('ap-facebox', 'ap-facebox--' + look, p.active && 'is-active', 'ap-facebox--move', p.className),
        style: { left: facePart(p.x), top: facePart(p.y), width: facePart(p.width), height: facePart(p.height) },
        role: 'slider', tabIndex: 0, 'aria-label': p['aria-label'], 'aria-valuemin': 0, 'aria-valuemax': 100,
        'aria-valuenow': mv.value, 'aria-valuetext': mv.valueText, 'aria-describedby': mv.describedBy,
        onPointerDown: mv.onPointerDown, onPointerMove: mv.onPointerMove, onPointerUp: mv.onPointerUp,
        onPointerCancel: mv.onPointerUp, onWheel: mv.onWheel, onKeyDown: mv.onKeyDown
      });
    }
    return h(press ? 'button' : 'div', Object.assign({
      className: cx('ap-facebox', 'ap-facebox--' + look, p.active && 'is-active', p.className),
      style: { left: facePart(p.x), top: facePart(p.y), width: facePart(p.width), height: facePart(p.height) },
      'aria-label': has(p['aria-label']) ? p['aria-label'] : (named ? p.label : undefined)
    }, press ? { type: 'button', onClick: p.onClick } : { role: 'img' }),
      named ? h('span', { className: 'ap-facebox__label' }, p.label) : null);
  }

  // A face cut out of a picture: the picture's own thumbnail behind a small frame, placed (place: its size and offset
  // in px) so that the face fills it; without a place the picture covers the frame. Round in place of an icon; dashed
  // and empty while its picture waits for an answer. A button with onClick; without a name, decoration.
  // selected: ticked in a grid of faces (the Faces view, board 151), a tile's accent edge; focused: the keys' place, for a still board.
  // turn: quarter turns clockwise the picture is drawn with, place being where it goes once turned. icon: without a picture,
  // what stands in the frame's middle, a tag's kind; round, it has no ground.
  function cutPx(v) { return +(Number(v) || 0).toFixed(2) + 'px'; }
  function turnedStyle(pl, turn) {
    var swap = turn % 2 === 1, w = swap ? pl.height : pl.width, t = swap ? pl.width : pl.height;
    var s = { width: cutPx(w), height: cutPx(t), left: cutPx(pl.left + (pl.width - w) / 2), top: cutPx(pl.top + (pl.height - t) / 2) };
    if (turn) s.transform = 'rotate(' + turn * 90 + 'deg)';
    return s;
  }
  function FaceCutout(p) {
    var size = Number(p.size) > 0 ? Number(p.size) : 40;
    var style = { width: cutPx(size), height: cutPx(size) };
    if (has(p.tone)) style.background = p.tone;
    var pl = p.place;
    var img = has(p.src) && !p.waiting ? (pl
      ? h('img', { src: p.src, alt: '', draggable: false, style: turnedStyle(pl, Number(p.turn) || 0) })
      : h('img', { className: 'ap-cutout__cover', src: p.src, alt: '', draggable: false })) : null;
    var bare = !has(p.src) && !p.waiting && has(p.icon);
    if (bare) img = h(Icon, { name: p.icon });
    var named = has(p['aria-label']);
    var tiled = p.children != null || has(p.badge);
    var cut = h(p.onClick ? 'button' : 'span', Object.assign({
      className: cx('ap-cutout', p.shape === 'round' && 'ap-cutout--round', p.waiting && 'ap-cutout--waiting', p.suggested && 'ap-cutout--suggested', p.selected && 'is-selected', p.focused && 'is-focused', bare && 'ap-cutout--icon', !tiled && p.className),
      style: style
    }, p.onClick ? { type: 'button', onClick: p.onClick, 'aria-label': p['aria-label'], 'aria-pressed': p.selected == null ? undefined : !!p.selected }
      : (named ? { role: 'img', 'aria-label': p['aria-label'] } : { 'aria-hidden': true })), img);
    if (!tiled) return cut;
    // In a grid of faces (board 163): the tick over the face and the score on its badge, beside the cut-out's button, never in it.
    var stay = function (e) { e.stopPropagation(); };
    return h('span', { className: cx('ap-cutout-tile', p.className) }, cut,
      p.children != null ? h('span', { className: 'ap-cutout__over', onClick: stay, onDoubleClick: stay }, p.children) : null,
      has(p.badge) ? h('span', { className: 'ap-cutout__badge' }, p.badge) : null);
  }

  // The site's movement (boards 185 to 188): every movement here is the site's, never the app's. Each reads its
  // motion token, and under reduced motion each draws its end at once: nothing rises, drifts, fades or types.
  function reducedMotion() {
    return !!(window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches);
  }
  // A motion token read where it applies: "360ms cubic-bezier(...)" as its milliseconds and its easing.
  function motionOf(el, name, ms, easing) {
    var v = el ? getComputedStyle(el).getPropertyValue('--' + name).trim() : '';
    var m = /^(\d+(?:\.\d+)?)(ms|s)\s*(.*)$/.exec(v);
    if (!m) return { ms: ms, easing: easing };
    return { ms: parseFloat(m[1]) * (m[2] === 's' ? 1000 : 1), easing: m[3] || easing };
  }
  // True from the first time the element comes into view; at once where nothing can tell.
  function useSeen(ref, watch) {
    var s = useState(false);
    React.useEffect(function () {
      if (!watch || s[0]) return undefined;
      var el = ref.current;
      if (!el || !window.IntersectionObserver) { s[1](true); return undefined; }
      var io = new IntersectionObserver(function (es) {
        if (es.some(function (e) { return e.isIntersecting; })) { s[1](true); io.disconnect(); }
      }, { rootMargin: '0px 0px -12% 0px' });
      io.observe(el);
      return function () { io.disconnect(); };
    }, [watch, s[0]]);
    return s[0];
  }

  // A part of a site's page that comes into view once: it rises reveal-rise and fades in (motion-reveal), index
  // times motion-stagger after the first of its row. Without script it is simply there; shown fixes a still board's state.
  function Reveal(p) {
    var ref = React.useRef(null);
    var armed = useState(false);
    React.useEffect(function () { armed[1](true); }, []);
    var seen = useSeen(ref, p.shown == null);
    var shown = p.shown != null ? !!p.shown : seen;
    return h(p.as || 'div', {
      ref: ref,
      className: cx('ap-reveal', (armed[0] || p.shown != null) && 'is-armed', shown && 'is-shown', p.className),
      style: { '--reveal-i': Number(p.index) || 0 }
    }, p.children);
  }

  // A wall of the library's pictures, a few rows drifting slowly sideways, each the other way to the one above:
  // the home page's ground behind the hero. Decoration, hidden from a screen reader; it drifts for half a minute from
  // when it is first seen and then stays, and stops under the pointer, with still, and under reduced motion.
  function TileWall(p) {
    var tiles = Array.isArray(p.tiles) ? p.tiles : [];
    var rows = Math.max(1, Number(p.rows) || 3);
    var size = Number(p.height) > 0 ? Number(p.height) : 120;
    var ref = React.useRef(null);
    var over = useState(false);
    var seen = useSeen(ref, !p.still);
    React.useEffect(function () {
      if (!seen || p.still) return undefined;
      var t = setTimeout(function () { over[1](true); }, 30000);
      return function () { clearTimeout(t); };
    }, [seen, p.still]);
    var out = [];
    for (var r = 0; r < rows; r++) {
      var own = tiles.filter(function (_, i) { return i % rows === r; });
      if (!own.length) own = tiles;
      out.push(h('div', { key: r, className: cx('ap-tilewall__row', r % 2 && 'ap-tilewall__row--back'), style: { animationDelay: (-r * 17) + 's' } },
        own.concat(own).map(function (t, i) {
          return h('span', { key: i, className: 'ap-tilewall__cell', style: { width: Math.round(size * (Number(t.ratio) || 0.75)) } },
            h(GridTile, { height: size, tone: t.tone, src: t.src }));
        })));
    }
    return h('div', { ref: ref, className: cx('ap-tilewall', (p.still || over[0]) && 'is-still', p.className), 'aria-hidden': true }, out);
  }

  // The app's screens in one frame, one per feature, named by tabs over it. It moves on by itself every
  // motion-turn, a line under the tab filling as it waits, and crossfades (motion-crossfade), once round and back to
  // the first; it waits under the pointer or the focus, and stays where the visitor chose. Under reduced motion it
  // never moves on.
  function Showcase(p) {
    var items = Array.isArray(p.items) ? p.items : [];
    var st = useValue(p.value, p.defaultValue || 0, p.onChange);
    var chose = useState(false);
    var over = useState(false);
    var id = React.useId();
    var n = items.length;
    var at = Math.min(Math.max(0, Number(st[0]) || 0), Math.max(0, n - 1));
    var auto = p.auto !== false && !chose[0] && n > 1 && p.progress == null && !reducedMotion();
    function pick(i) { chose[1](true); st[1](i); }
    function key(e, i) {
      var to = e.key === 'ArrowRight' ? i + 1 : e.key === 'ArrowLeft' ? i - 1 : e.key === 'Home' ? 0 : e.key === 'End' ? n - 1 : null;
      if (to == null) return;
      e.preventDefault();
      to = (to + n) % n;
      pick(to);
      var b = document.getElementById(id + 't' + to);
      if (b) b.focus();
    }
    function bar(i) {
      if (i !== at) return null;
      if (p.progress != null) return h('span', { className: 'ap-showcase__fill is-still', style: { transform: 'scaleX(' + Math.min(1, Math.max(0, Number(p.progress))) + ')' } });
      if (!auto) return null;
      return h('span', { key: 'f' + at, className: 'ap-showcase__fill', onAnimationEnd: function () { if (at === n - 1) pick(0); else st[1](at + 1); } });
    }
    return h('div', {
      className: cx('ap-showcase', (over[0] || p.paused) && 'is-paused', p.className),
      onMouseEnter: function () { over[1](true); }, onMouseLeave: function () { over[1](false); },
      onFocus: function () { over[1](true); }, onBlur: function () { over[1](false); }
    },
      h('div', { className: 'ap-showcase__tabs', role: 'tablist', 'aria-label': p['aria-label'] }, items.map(function (it, i) {
        var cur = i === at;
        return h('button', {
          key: i, type: 'button', role: 'tab', id: id + 't' + i, 'aria-selected': cur, 'aria-controls': id + 'p', tabIndex: cur ? 0 : -1,
          className: cx('ap-showcase__tab', cur && 'is-current'), onClick: function () { pick(i); }, onKeyDown: function (e) { key(e, i); }
        }, it.icon ? h(Icon, { name: it.icon }) : null, h('span', null, it.label), h('span', { className: 'ap-showcase__bar', 'aria-hidden': true }, bar(i)));
      })),
      h('div', { className: 'ap-showcase__stage', role: 'tabpanel', id: id + 'p', 'aria-labelledby': id + 't' + at },
        items.map(function (it, i) {
          return h('div', { key: i, className: cx('ap-showcase__slide', i === at && 'is-current'), 'aria-hidden': i !== at }, it.figure);
        })));
  }

  // The button of what plays by itself: Pause while it plays, then Play, or Play again once all of it has. With idle it
  // is gone and its place kept; compact, its icon alone, its word kept for a screen reader.
  function PlayButton(p) {
    var state = p.state || 'playing';
    var word = state === 'over' ? p.againText || 'Play again' : state === 'paused' ? p.playText || 'Play' : p.pauseText || 'Pause';
    return h('span', { className: cx('ap-play', p.compact && 'ap-play--compact', p.className) },
      h('button', {
        type: 'button', onClick: p.onClick,
        className: cx('ap-btn', state === 'idle' && 'is-idle', (state === 'paused' || state === 'over') && 'is-resting', state === 'over' && 'is-over')
      }, h(Icon, { name: 'pause' }), h(Icon, { name: 'play' }), h('span', null, word)));
  }

  // One tile: the words over the figure. The light in its rim follows the pointer.
  function FeatureTile(p) {
    var it = p.item;
    var dot = React.useRef(null);
    function move(e) {
      if (e.pointerType !== 'mouse' || !dot.current) return;
      var r = e.currentTarget.getBoundingClientRect();
      dot.current.style.transform = 'translate(' + (e.clientX - r.left) + 'px,' + (e.clientY - r.top) + 'px)';
    }
    return h('section', { className: 'ap-ftile', onPointerMove: move },
      h('span', { className: 'ap-ftile__light', 'aria-hidden': true }, h('i', { ref: dot })),
      h(FeatureWords, { kicker: it.kicker, title: it.title, points: it.points }, it.text), it.figure);
  }
  // The features as tiles in two rows, a wide and a narrow one, then a narrow and a wide one, each with its words over a
  // Figure, which may play a scene of the page's own over its screenshot. One column under the medium breakpoint.
  function FeatureTiles(p) {
    var items = Array.isArray(p.items) ? p.items : [];
    return h('div', { className: cx('ap-ftiles', !reducedMotion() && 'has-light', p.stacked && 'ap-ftiles--stacked', p.className) },
      h('div', { className: 'ap-ftiles__grid' }, items.map(function (it, i) { return h(FeatureTile, { key: i, item: it }); })),
      p.control ? h('div', { className: 'ap-ftiles__control' }, p.control) : null);
  }

  // Retired: board 203 draws it, the site no longer does; its features are FeatureTiles (board 240).
  // Features told down the page: the steps' words scroll by on one side while one frame stays on the other
  // (sticky), crossfading to the screen of the step in the middle of the view. Under the medium breakpoint, or
  // stacked, it is a column of FeatureBlocks, each with its own figure.
  // The nearest ancestor that scrolls (a board's panel), or null for the page itself.
  function scrollRoot(el) {
    for (var n = el && el.parentElement; n && n !== document.body; n = n.parentElement) {
      var o = getComputedStyle(n).overflowY;
      if ((o === 'auto' || o === 'scroll') && n.scrollHeight > n.clientHeight) return n;
    }
    return null;
  }
  // Which point of a step is lit at progress p: none before 15% and from 85%, the rest shared evenly (board 203).
  function storyPoint(p, n) {
    if (!n || p < 0.15 || p >= 0.85) return -1;
    return Math.min(n - 1, Math.floor((p - 0.15) / 0.7 * n));
  }
  function pad2(n) { return n < 10 ? '0' + n : String(n); }

  function ScrollStory(p) {
    var steps = Array.isArray(p.steps) ? p.steps : [];
    var own = useState(0);
    var at = p.current != null ? Number(p.current) : own[0];
    var refs = React.useRef([]);
    var root = React.useRef(null);
    var lens = !!p.lens && !p.stacked;
    var lit = useState(-1);
    var point = p.point != null ? Number(p.point) : lit[0];
    React.useEffect(function () {
      if (p.current != null || !window.IntersectionObserver) return undefined;
      var io = new IntersectionObserver(function (es) {
        es.forEach(function (e) { if (e.isIntersecting) own[1](Number(e.target.getAttribute('data-step'))); });
      }, { root: scrollRoot(root.current), rootMargin: '-49.5% 0px -49.5% 0px' }); // the middle line: the same place down or up
      refs.current.forEach(function (el) { if (el) io.observe(el); });
      return function () { io.disconnect(); };
    }, [p.current, steps.length]);
    // With lens, how far the current step is read: the middle line's place in it, 0 to 1, on the step as --story-p.
    React.useEffect(function () {
      if (!lens || p.current != null) return undefined;
      var sc = scrollRoot(root.current), queued = false;
      function measure() {
        queued = false;
        var el = refs.current[at]; if (!el) return;
        var r = el.getBoundingClientRect();
        var box = sc ? sc.getBoundingClientRect() : { top: 0, height: window.innerHeight };
        var q = Math.max(0, Math.min(1, (box.top + box.height / 2 - r.top) / r.height));
        el.style.setProperty('--story-p', q.toFixed(3));
        lit[1](storyPoint(q, list(steps[at] && steps[at].points).length));
      }
      function onScroll() { if (!queued) { queued = true; requestAnimationFrame(measure); } }
      var target = sc || window;
      target.addEventListener('scroll', onScroll, { passive: true });
      window.addEventListener('resize', onScroll);
      measure();
      return function () { target.removeEventListener('scroll', onScroll); window.removeEventListener('resize', onScroll); };
    }, [lens, p.current, at, steps.length]);
    var stage = React.useRef(null);
    var frame = useState(null);
    var text = useState(null);
    var alt = p.side === 'alternate';
    React.useEffect(function () {
      if (has(p.stepHeight) || !stage.current || !window.ResizeObserver) return undefined;
      // The frame's height; alternating, the tallest step's words too: each step then holds the frame and its
      // words, so the frame changes sides while no words stand beside it, never sliding over the next ones.
      var ro = new ResizeObserver(function () {
        frame[1](stage.current.offsetHeight + 'px');
        if (alt) text[1](Math.max.apply(null, refs.current.map(function (el) { return el && el.firstElementChild ? el.firstElementChild.offsetHeight : 0; })) + 'px');
      });
      ro.observe(stage.current);
      refs.current.forEach(function (el) { if (el && el.firstElementChild) ro.observe(el.firstElementChild); });
      return function () { ro.disconnect(); };
    }, [p.stepHeight, alt, steps.length]);
    var style = has(p.stepHeight) ? { '--story-step': p.stepHeight } : frame[0] ? { '--story-frame': frame[0] } : undefined;
    if (style && text[0] && !has(p.stepHeight)) style['--story-text'] = text[0];
    var spot = lens && steps[at] && Array.isArray(steps[at].spots) && point >= 0 ? steps[at].spots[point] : null;
    var lastSpot = React.useRef(null); // the dimming fades out where it was, not from a corner
    if (spot) lastSpot.current = spot;
    var backdrops = lens && steps.some(function (s) { return has(s.backdrop); });
    return h('div', {
      ref: root,
      className: cx('ap-story', p.side === 'start' && 'ap-story--start', alt && 'ap-story--alternate', alt && at % 2 === 1 && 'is-flipped', p.stacked && 'ap-story--stacked', lens && 'ap-story--lens', p.className),
      style: style
    },
      h('ol', { className: 'ap-story__steps', 'aria-label': p['aria-label'] }, steps.map(function (s, i) {
        var block = h(FeatureBlock, { kicker: s.kicker, title: s.title, points: s.points, figure: s.figure, stacked: true, lit: lens && i === at ? point : undefined }, s.text);
        return h('li', { key: i, 'data-step': i, ref: function (el) { refs.current[i] = el; }, className: cx('ap-story__step', i === at && 'is-current'),
          style: lens && i === at && p.progress != null ? { '--story-p': p.progress } : undefined },
          lens ? h('div', { className: 'ap-story__words' },
            h('span', { className: 'ap-story__count', 'aria-hidden': true }, h('b', null, pad2(i + 1)), ' / ' + pad2(steps.length), h('span', { className: 'ap-story__bar' })),
            block) : block);
      })),
      h('div', { className: 'ap-story__stage', ref: stage, 'aria-hidden': true },
        backdrops ? h('div', { className: 'ap-story__glow' }, steps.map(function (s, i) {
          return h('span', { key: i, className: i === at ? 'is-current' : undefined, style: has(s.backdrop) ? { backgroundImage: 'url("' + s.backdrop + '")' } : undefined });
        })) : null,
        steps.map(function (s, i) {
          var on = i === at && spot;
          return h('div', { key: i, className: cx('ap-story__slide', i === at && 'is-current'),
            style: on ? { '--story-z': 'var(--story-zoom, 1.8)', '--story-x': spot.x + '%', '--story-y': spot.y + '%' } : undefined },
            s.figure,
            lens ? h('span', { className: cx('ap-story__spot', on && 'is-on'), style: lastSpot.current ? { left: lastSpot.current.x + '%', top: lastSpot.current.y + '%' } : undefined }) : null);
        })));
  }

  // Whether a picture of the demo answers what was typed: each word the start of one of its words; a word after
  // minus leaves out, a key before a colon (tag:) is read past, and words under three letters are ignored.
  function demoMatches(tile, query) {
    var own = list(tile.words).map(function (w) { return String(w).toLowerCase(); });
    return query.toLowerCase().split(/\s+/).every(function (w) {
      var not = w.charAt(0) === '-';
      var word = (not ? w.slice(1) : w).replace(/^[a-z]+:/, '');
      if (word.length < (not || w.indexOf(':') > 0 ? 1 : 3)) return true;
      var hit = own.some(function (o) { return o.indexOf(word) === 0; });
      return not ? !hit : hit;
    });
  }
  // The demo's answer: the pictures that match first (a sample's own ranking where it has one), then the rest.
  function demoOrder(tiles, query, sample) {
    if (!query.trim()) return { order: tiles.map(function (t) { return t.id; }), hits: null };
    var hits = sample && Array.isArray(sample.matches) ? sample.matches.slice()
      : tiles.filter(function (t) { return demoMatches(t, query); }).map(function (t) { return t.id; });
    var rest = tiles.map(function (t) { return t.id; }).filter(function (x) { return hits.indexOf(x) < 0; });
    return { order: hits.concat(rest), hits: hits };
  }
  // Each tile slides from where it was to where it now is (motion-reveal), once the grid is drawn again.
  function useSlide(ref) {
    var last = React.useRef({});
    React.useLayoutEffect(function () {
      var el = ref.current;
      if (!el) return;
      var cells = el.querySelectorAll('[data-tile]');
      var now = {};
      cells.forEach(function (c) { now[c.getAttribute('data-tile')] = c.getBoundingClientRect(); });
      var m = motionOf(el, 'motion-reveal', 360, 'cubic-bezier(0.2, 0, 0, 1)');
      if (!reducedMotion() && m.ms > 0) cells.forEach(function (c) {
        var id = c.getAttribute('data-tile'); var was = last.current[id]; var is = now[id];
        if (!was || !c.animate || (was.left === is.left && was.top === is.top)) return;
        c.animate([{ transform: 'translate(' + (was.left - is.left) + 'px,' + (was.top - is.top) + 'px)' }, { transform: 'none' }], { duration: m.ms, easing: m.easing });
      });
      last.current = now;
    });
  }

  // A search to try on the page, over a few pictures of the demo library: samples type themselves into the field
  // (motion-type a letter) and the grid answers, the pictures that match sliding to the front and the rest dimmed.
  // With autoplay it runs the samples once each when it is in view, with a PlayButton at their end; the visitor's own
  // search, a chip or Pause holds it, until Play.
  function TryDemo(p) {
    var tiles = Array.isArray(p.tiles) ? p.tiles : [];
    var samples = Array.isArray(p.samples) ? p.samples : [];
    var q = useState(p.value || '');
    var shownQ = useState(p.value || '');
    var active = useState(p.sample != null ? Number(p.sample) : null);
    var typing = useState(false);
    var held = useState(false);
    var to = useState(0);
    var ref = React.useRef(null);
    var grid = React.useRef(null);
    var timer = React.useRef(null);
    var seen = useSeen(ref, !!p.autoplay);
    function stop() { if (timer.current) { clearInterval(timer.current); timer.current = null; } }
    function play(i, byHand) {
      var s = samples[i];
      if (!s) return;
      if (byHand) held[1](true); else to[1](i + 1);
      stop();
      active[1](i);
      var full = s.query || '';
      var step = motionOf(ref.current, 'motion-type', 40, '').ms;
      if (reducedMotion() || step <= 0) { q[1](full); shownQ[1](full); return; }
      var k = 0;
      typing[1](true);
      q[1]('');
      timer.current = setInterval(function () {
        k++;
        q[1](full.slice(0, k));
        if (k >= full.length) { stop(); typing[1](false); shownQ[1](full); }
      }, step);
    }
    React.useEffect(function () { return stop; }, []);
    React.useEffect(function () {
      if (!p.autoplay || !seen || held[0] || typing[0] || reducedMotion() || to[0] >= samples.length) return undefined;
      var t = setTimeout(function () { play(to[0], false); }, to[0] ? 3600 : 600);
      return function () { clearTimeout(t); };
    }, [p.autoplay, seen, held[0], typing[0], to[0]]);
    var over = to[0] >= samples.length;
    var state = p.playing || (reducedMotion() || !seen ? 'idle' : !held[0] && (!over || typing[0]) ? 'playing' : over ? 'over' : 'paused');
    // Pause answers the sample being typed at once; Play goes on with the next, Play again with the first.
    function press() {
      if (state !== 'playing') { if (over) to[1](0); held[1](false); return; }
      held[1](true);
      if (!typing[0]) return;
      stop();
      typing[1](false);
      q[1](samples[active[0]].query);
      shownQ[1](samples[active[0]].query);
    }
    var sample = active[0] != null ? samples[active[0]] : null;
    var res = demoOrder(tiles, shownQ[0], sample && sample.query === shownQ[0] ? sample : null);
    useSlide(grid);
    var byId = {};
    tiles.forEach(function (t) { byId[t.id] = t; });
    var count = res.hits ? (p.countText || '{n} of {count}').replace('{n}', res.hits.length).replace('{count}', tiles.length) : (p.allText || '');
    return h('div', { ref: ref, className: cx('ap-trydemo', p.className) },
      h(Field, {
        search: true, size: 'lg', value: q[0], placeholder: p.placeholder, 'aria-label': p['aria-label'], focused: typing[0],
        onChange: function (v) { stop(); typing[1](false); held[1](true); active[1](null); q[1](v); shownQ[1](v); }
      }),
      h('div', { className: 'ap-trydemo__samples' },
        has(p.samplesLabel) ? h('span', { className: 'ap-trydemo__label' }, p.samplesLabel) : null,
        samples.map(function (s, i) {
          return h(Chip, { key: i, variant: active[0] === i ? 'filter' : 'tag', swatch: s.swatch, pressIcon: 'search', onClick: function () { play(i, true); } }, s.label);
        }),
        p.autoplay || p.playing ? h(PlayButton, { state: state, pauseText: p.pauseText, playText: p.playText, againText: p.againText, onClick: press }) : null),
      h('div', { ref: grid, className: 'ap-trydemo__grid' }, res.order.map(function (x) {
        var t = byId[x];
        var out = res.hits && res.hits.indexOf(x) < 0;
        return h('div', { key: x, 'data-tile': x, className: cx('ap-trydemo__cell', out && 'is-out') },
          h(GridTile, { ratio: t.ratio || '3 / 4', tone: t.tone, src: t.src, title: t.title }));
      })),
      h('span', { className: 'ap-trydemo__count', 'aria-live': 'polite' }, res.hits && !res.hits.length && has(p.emptyText) ? p.emptyText : count));
  }


  // Extensions (boards 189 to 200) -----------------------------------------------------------------------------------

  // The app's frame around an extension's view, the same in every place: a head with the extension's icon, the place's
  // title, the view's title in mute and a menu; under it the blocks, or one of the frame's states in their place.
  var FRAME_STATES = {
    loading: null,
    failed: { icon: 'alert', tone: 'danger' },
    unreachable: { icon: 'alert', tone: 'warn' },
    needs: { icon: 'info', tone: 'warn' },
    off: { icon: 'pause', tone: 'idle' }
  };
  function BlockFrame(p) {
    var state = p.state || 'ready';
    var level = Number(p.level) === 2 ? 2 : 3;
    var st = FRAME_STATES[state];
    var fold = p.open !== undefined || p.defaultOpen !== undefined || !!p.onToggle;
    var openSt = useValue(p.open, p.defaultOpen, p.onToggle);
    var open = !fold || !!openSt[0];
    var titleClass = cx('ap-bframe__title', level === 2 && 'ap-bframe__title--l2');
    var after = !open && has(p.summary) ? p.summary : p.viewTitle;
    var titles = h('span', { className: titleClass, role: fold ? undefined : 'heading', 'aria-level': fold ? undefined : level }, p.title,
      has(after) ? h('span', { className: 'ap-bframe__view' }, after) : null);
    var mark = h(ExtensionIcon, { name: p.icon, src: p.iconSrc });
    // With a fold the heading holds the button: the chevron, the mark and the titles are one button inside it.
    var head = h('div', { className: 'ap-bframe__head' },
      fold ? h('span', { className: 'ap-bframe__heading', role: 'heading', 'aria-level': level },
        h('button', { type: 'button', className: 'ap-bframe__fold ap-ring', 'aria-expanded': open, onClick: function () { openSt[1](!open); } },
          h(Icon, { name: open ? 'chevron-down' : 'chevron-right', size: 12 }), mark, titles)) : mark,
      fold ? null : titles,
      state === 'loading' && p.children ? h('span', { className: 'ap-bframe__wait', 'aria-live': 'polite' }, p.loadingLabel || 'Loading') : null,
      Array.isArray(p.menu) && p.menu.length ? h(MenuButton, { iconOnly: true, icon: 'more', size: 'xs', variant: 'plain', align: 'end', 'aria-label': p.menuLabel || 'More', items: p.menu, onSelect: p.onMenu }) : null);
    var body;
    if (!open) body = null;
    else if (state === 'ready' || (state === 'loading' && p.children)) {
      body = h('div', { className: cx('ap-bframe__body', state === 'loading' && 'is-waiting') }, p.children);
    } else if (state === 'loading') {
      body = h('div', { className: 'ap-bframe__body' }, h('div', { className: 'ap-bframe__skeleton', role: 'status', 'aria-label': p.loadingLabel || 'Loading' }, h('span'), h('span'), h('span')));
    } else {
      body = h('div', { className: cx('ap-bframe__state', 'ap-bframe__state--' + st.tone), role: state === 'failed' ? 'alert' : 'status' },
        h(Icon, { name: st.icon }),
        h('div', { className: 'ap-bframe__statetext' },
          h('span', { className: 'ap-bframe__statetitle' }, p.stateTitle),
          has(p.reason) ? h('span', { className: 'ap-bframe__reason' }, p.reason) : null,
          p.needs ? h(Snippet, { 'aria-label': p.stateTitle, copied: p.copied, copyLabel: p.copyLabel, copiedLabel: p.copiedLabel, onCopy: p.onCopy }, p.needs) : null),
        has(p.action) ? h(Button, { size: 'sm', onClick: p.onAction }, p.action) : null);
    }
    return h('section', { className: cx('ap-bframe', p.panel && 'ap-bframe--panel', p.className), 'aria-label': p['aria-label'] || p.title, 'aria-busy': state === 'loading' || undefined }, head, body,
      open && has(p.from) ? h('span', { className: 'ap-bframe__from' }, p.from) : null);
  }

  // A picture an extension made, with places on it to press: rectangles and polygons in the picture's own pixels,
  // scaled with it. Each hotspot is a button in reading order; a hotspot naming a file shows its preview.
  function ImageMap(p) {
    var w = parseFloat(p.width) || 640, ht = parseFloat(p.height) || 400;
    var spots = Array.isArray(p.hotspots) ? p.hotspots : [];
    var hover = useValue(p.hovered, null, null);
    var keyed = useState(null);
    function shape(s, i) {
      var c = s.coords || [];
      var ring = p.focused === i || (p.focused === undefined && keyed[0] === i);
      var on = hover[0] === i || ring;
      var common = { key: i, className: cx('ap-imap__spot', on && 'is-on', ring && 'is-focus'), tabIndex: 0, role: 'button', 'aria-label': s.label,
        onMouseEnter: function () { hover[1](i); }, onMouseLeave: function () { hover[1](null); },
        onFocus: function (e) { hover[1](i); var shows = true; try { shows = e.currentTarget.matches(':focus-visible'); } catch (err) { shows = true; } keyed[1](shows ? i : null); },
        onBlur: function () { hover[1](null); keyed[1](null); },
        onClick: function (e) { e.stopPropagation(); if (p.onHotspot) p.onHotspot(i); }, onKeyDown: function (e) { if ((e.key === 'Enter' || e.key === ' ') && p.onHotspot) { e.preventDefault(); p.onHotspot(i); } } };
      if (s.shape === 'poly') {
        var pts = [];
        for (var k = 0; k + 1 < c.length; k += 2) pts.push(c[k] + ',' + c[k + 1]);
        return h('polygon', Object.assign({ points: pts.join(' ') }, common));
      }
      return h('rect', Object.assign({ x: c[0], y: c[1], width: c[2] - c[0], height: c[3] - c[1], rx: 2 }, common));
    }
    var tip = null;
    var at = has(p.hovered) ? p.hovered : (has(p.focused) ? p.focused : hover[0]);
    if (at !== null && at !== undefined && spots[at]) {
      var s = spots[at], c = s.coords || [0, 0];
      var xs = [], ys = [];
      for (var k = 0; k + 1 < c.length; k += 2) { xs.push(c[k]); ys.push(c[k + 1]); }
      var left = Math.min.apply(null, xs) / w * 100, top = Math.max.apply(null, ys) / ht * 100;
      tip = h('div', { className: 'ap-imap__tip', style: { left: left + '%', top: 'calc(' + top + '% + 6px)' } },
        s.preview ? h('div', { className: 'ap-imap__preview', style: { background: s.preview } }) : null,
        h('span', null, s.label));
    }
    var zoom = has(p.zoomLabel) && !!p.onZoom;
    return h('figure', { className: cx('ap-imap', zoom && 'is-zoom', p.className) },
      h('div', { className: 'ap-imap__stage', style: { aspectRatio: w + ' / ' + ht }, onClick: zoom && p.zoomOnPicture !== false ? function () { p.onZoom(); } : undefined },
        p.src ? h('img', { src: p.src, alt: p.alt || '', className: 'ap-imap__img' }) : h('div', { className: 'ap-imap__img', role: 'img', 'aria-label': p.alt, style: { background: p.tone || 'var(--raised, #f2f2f2)' } }, p.children),
        h('svg', { className: 'ap-imap__layer', viewBox: '0 0 ' + w + ' ' + ht, preserveAspectRatio: 'none' }, spots.map(shape)),
        tip,
        zoom ? h('span', { className: 'ap-imap__zoom' }, h(Button, { size: 'xs', icon: 'zoom-in', iconOnly: true, 'aria-label': p.zoomLabel, title: p.zoomLabel, onClick: function (e) { if (e && e.stopPropagation) e.stopPropagation(); p.onZoom(); } })) : null),
      has(p.caption) ? h('figcaption', { className: 'ap-imap__caption' }, p.caption) : null);
  }

  // A chart from an extension's numbers, in the system's colours: bar, line, scatter or heatmap. The first series is
  // in `accent`, the others in the chart palette; Show as table gives the same numbers as a Table.
  // Past six series the colours start again in a second pass: a dashed line and a hollow mark, never more hues.
  var CHART_COLOURS = ['var(--chart-1, #151515)', 'var(--chart-2, #3f6fb5)', 'var(--chart-3, #b06a12)', 'var(--chart-4, #2f8a5b)', 'var(--chart-5, #8f4a8a)', 'var(--chart-6, #6b7f93)'];
  function chartColour(si) { return CHART_COLOURS[si % CHART_COLOURS.length]; }
  function chartSecond(si) { return si >= CHART_COLOURS.length; }
  // A mark's look: filled in its colour, or in the second pass hollow, its edge in the colour on panel.
  function chartPaint(si) { return chartSecond(si) ? { style: { stroke: chartColour(si) } } : { fill: chartColour(si) }; }
  function useWidth(ref, fallback) {
    var s = useState(fallback);
    React.useEffect(function () {
      if (!ref.current || typeof ResizeObserver === 'undefined') return undefined;
      var ro = new ResizeObserver(function (e) { var w = Math.round(e[0].contentRect.width); if (w) s[1](w); });
      ro.observe(ref.current);
      return function () { ro.disconnect(); };
    }, []);
    return s[0];
  }
  function niceMax(v) {
    if (v <= 0) return 1;
    var m = Math.pow(10, Math.floor(Math.log10(v)));
    var n = v / m;
    return (n <= 1 ? 1 : n <= 2 ? 2 : n <= 5 ? 5 : 10) * m;
  }
  // What every mark takes: its name, the one Tab stop, the pointer, the focus and the keys. Left and Right go along
  // a series, Up and Down between series; Enter, Space or a click presses it.
  function chartMarkProps(o, si, pi, name) {
    var isStop = o.stop && o.stop.series === si && o.stop.point === pi;
    var ring = o.focus && o.focus.series === si && o.focus.point === pi;
    return { className: cx('ap-chart__mark', ring && 'is-focus'), tabIndex: isStop ? 0 : -1, role: o.onPoint ? 'button' : 'img', 'aria-label': name, 'data-at': si + '-' + pi,
      onMouseEnter: function () { o.show({ series: si, point: pi }); }, onMouseLeave: function () { o.show(null); },
      onFocus: function () { o.setStop({ series: si, point: pi }); o.show({ series: si, point: pi }); }, onBlur: function () { o.show(null); },
      onClick: function () { if (o.onPoint) o.onPoint({ series: si, point: pi }); },
      onKeyDown: function (e) {
        if (e.key === 'Enter' || e.key === ' ') { if (o.onPoint) { e.preventDefault(); o.onPoint({ series: si, point: pi }); } return; }
        var next = o.step({ series: si, point: pi }, e.key);
        if (!next) return;
        e.preventDefault();
        var svg = e.currentTarget.closest('svg');
        var to = svg && svg.querySelector('[data-at="' + next.series + '-' + next.point + '"]');
        if (to) to.focus();
      } };
  }
  function chartStep(series, at, key) {
    var along = key === 'ArrowRight' ? 1 : key === 'ArrowLeft' ? -1 : 0, across = key === 'ArrowDown' ? 1 : key === 'ArrowUp' ? -1 : 0;
    if (along) {
      var pi = at.point + along, n = ((series[at.series] || {}).points || []).length;
      return pi >= 0 && pi < n ? { series: at.series, point: pi } : null;
    }
    for (var s = at.series + across; across && s >= 0 && s < series.length; s += across) {
      var count = (series[s].points || []).length;
      if (count) return { series: s, point: Math.min(at.point, count - 1) };
    }
    return null;
  }
  function chartStepCell(cells, at, key) {
    var from = cells[at];
    var along = key === 'ArrowRight' ? 1 : key === 'ArrowLeft' ? -1 : 0, across = key === 'ArrowDown' ? 1 : key === 'ArrowUp' ? -1 : 0;
    if (!from || (!along && !across)) return null;
    var line = [];
    cells.forEach(function (c) { var v = along ? c.x : c.y; if (line.indexOf(v) < 0) line.push(v); });
    var by = along || across;
    for (var i = line.indexOf(along ? from.x : from.y) + by; i >= 0 && i < line.length; i += by) {
      for (var k = 0; k < cells.length; k++) {
        if (along ? (cells[k].x === line[i] && cells[k].y === from.y) : (cells[k].y === line[i] && cells[k].x === from.x)) return k;
      }
    }
    return null;
  }
  // A bar, line or scatter chart's gridlines, ticks, lines and marks. A line or a scatter whose every x is a number
  // stands on a scale of numbers, else on bands; `stacked` puts a bar chart's series on top of each other.
  function chartMarks(kind, series, W, H, pad, o) {
    var cats = [], all = [];
    series.forEach(function (s) { (s.points || []).forEach(function (pt) { all.push(pt); if (cats.indexOf(String(pt.x)) < 0) cats.push(String(pt.x)); }); });
    var numeric = kind !== 'bar' && all.length > 0 && all.every(function (pt) { return typeof pt.x === 'number'; });
    var stack = !!o.stacked && kind === 'bar';
    var sums = {}, feet = series.map(function (s) { return (s.points || []).map(function (pt) { var f = stack ? (sums[String(pt.x)] || 0) : 0; sums[String(pt.x)] = f + pt.y; return f; }); });
    var tops = [];
    series.forEach(function (s, si) { (s.points || []).forEach(function (pt, pi) { tops.push(feet[si][pi] + pt.y); }); });
    var ymax = niceMax(Math.max.apply(null, tops.concat([0])));
    var least = Math.min.apply(null, tops.concat([0])), ymin = least < 0 ? -niceMax(-least) : 0;
    var xs = all.map(function (pt) { return +pt.x; });
    var xmin = numeric ? Math.min.apply(null, xs) : 0, xmax = numeric ? Math.max.apply(null, xs) : 1;
    var iw = Math.max(W - pad.l - pad.r, 1), ih = Math.max(H - pad.t - pad.b, 1);
    var band = iw / Math.max(cats.length, 1), bw = band * 0.7 / (stack ? 1 : Math.max(series.length, 1));
    function NX(v) { return pad.l + (xmax === xmin ? iw / 2 : (v - xmin) / (xmax - xmin) * iw); }
    function X(pt, si) {
      if (numeric) return NX(+pt.x);
      var i = cats.indexOf(String(pt.x));
      if (kind === 'bar') return pad.l + band * i + band * 0.15 + (stack ? 0 : bw * si);
      return pad.l + band * i + band / 2;
    }
    function Y(v) { return pad.t + ih - ((v - ymin) / (ymax - ymin)) * ih; }
    var out = [];
    for (var g = 0; g <= 4; g++) {
      var gy = pad.t + ih * g / 4;
      out.push(h('line', { key: 'g' + g, x1: pad.l, x2: W - pad.r, y1: gy, y2: gy, className: g === 4 ? 'ap-chart__axis' : 'ap-chart__grid' }));
      out.push(h('text', { key: 'gt' + g, x: pad.l - 6, y: gy + 4, className: 'ap-chart__tick', textAnchor: 'end' }, o.formatY(Math.round((ymin + (ymax - ymin) * (4 - g) / 4) * 100) / 100)));
    }
    var room = Math.max(1, Math.floor(iw / 56));
    if (numeric) {
      var n = xmax === xmin ? 0 : Math.min(4, room);
      for (var t = 0; t <= n; t++) {
        var tv = n ? xmin + (xmax - xmin) * t / n : xmin;
        out.push(h('text', { key: 'x' + t, x: NX(tv), y: H - pad.b + 16, className: 'ap-chart__tick', textAnchor: 'middle' }, o.formatX(tv)));
      }
    } else {
      var step = Math.ceil(cats.length / room);
      cats.forEach(function (c, i) {
        if (i % step) return;
        out.push(h('text', { key: 'x' + i, x: pad.l + band * i + band / 2, y: H - pad.b + 16, className: 'ap-chart__tick', textAnchor: 'middle' }, o.formatX(c)));
      });
    }
    series.forEach(function (s, si) {
      var col = chartColour(si), second = chartSecond(si);
      var pts = s.points || [];
      if (kind === 'line') {
        out.push(h('polyline', { key: 'l' + si, className: second ? 'ap-chart__line--second' : undefined, points: pts.map(function (pt) { return X(pt, si) + ',' + Y(pt.y); }).join(' '), fill: 'none', stroke: col, strokeWidth: 2, strokeLinejoin: 'round' }));
      }
      pts.forEach(function (pt, pi) {
        var on = o.shown && o.shown.series === si && o.shown.point === pi;
        var value = pt.label || o.formatY(pt.y);
        var props = chartMarkProps(o, si, pi, o.pointName(s.name, o.formatX(pt.x), value));
        if (second) props.className = cx(props.className, 'ap-chart__mark--hollow');
        var my;
        if (kind === 'bar') {
          var ya = Y(feet[si][pi]), yb = Y(feet[si][pi] + pt.y);
          my = Math.min(ya, yb);
          out.push(h('rect', Object.assign({ key: 'b' + si + '-' + pi, x: X(pt, si), y: my, width: Math.max(bw - 1, 1), height: Math.abs(ya - yb) }, chartPaint(si), props)));
        } else {
          my = Y(pt.y);
          out.push(h('circle', Object.assign({ key: 'p' + si + '-' + pi, cx: X(pt, si), cy: my, r: on ? 5 : kind === 'line' ? 3 : 4 }, chartPaint(si), props)));
        }
        if (on) out.push(h('text', { key: 'v', x: X(pt, si) + (kind === 'bar' ? 0 : 8), y: my - 8, className: 'ap-chart__value' }, value));
      });
    });
    return out;
  }
  function heatMarks(cells, W, H, pad, o) {
    var rows = [], cols = [], max = 0;
    cells.forEach(function (c) { if (rows.indexOf(c.y) < 0) rows.push(c.y); if (cols.indexOf(c.x) < 0) cols.push(c.x); max = Math.max(max, c.v); });
    var iw = Math.max(W - pad.l - pad.r, 1);
    var cw = iw / Math.max(cols.length, 1), ch = Math.max(H - pad.t - pad.b, 1) / Math.max(rows.length, 1);
    var out = cells.map(function (c, i) {
      return h('rect', Object.assign({ key: i, x: pad.l + cols.indexOf(c.x) * cw + 1, y: pad.t + rows.indexOf(c.y) * ch + 1, width: Math.max(cw - 2, 1), height: Math.max(ch - 2, 1), rx: 2, fill: 'var(--chart-1, #151515)', fillOpacity: max ? 0.08 + 0.92 * Math.max(c.v, 0) / max : 0 },
        chartMarkProps(o, 0, i, o.formatX(c.x) + ', ' + c.y + ': ' + o.formatY(c.v))));
    });
    rows.forEach(function (r, i) { out.push(h('text', { key: 'r' + i, x: pad.l - 6, y: pad.t + i * ch + ch / 2 + 4, className: 'ap-chart__tick', textAnchor: 'end' }, r)); });
    var step = Math.ceil(cols.length / Math.max(1, Math.floor(iw / 56)));
    cols.forEach(function (c, i) { if (i % step) return; out.push(h('text', { key: 'c' + i, x: pad.l + i * cw + cw / 2, y: H - pad.b + 16, className: 'ap-chart__tick', textAnchor: 'middle' }, o.formatX(c))); });
    var at = o.shown ? cells[o.shown.point] : null;
    if (at) out.push(h('text', { key: 'v', x: pad.l + cols.indexOf(at.x) * cw + cw / 2, y: pad.t + rows.indexOf(at.y) * ch + ch / 2 + 4, className: 'ap-chart__value', textAnchor: 'middle' }, o.formatY(at.v)));
    return out;
  }
  function Chart(p) {
    var ref = React.useRef(null);
    var W = useWidth(ref, parseFloat(p.width) || 560);
    var H = parseFloat(p.height) || 240;
    var kind = p.kind || 'bar';
    var heat = kind === 'heatmap';
    var series = Array.isArray(p.series) ? p.series : [];
    var cells = Array.isArray(p.cells) ? p.cells : [];
    var table = useValue(p.asTable, false, p.onTable);
    var shown = useState(null), stop = useState(null);
    var labels = p.labels || {};
    var formatX = p.formatX || String, formatY = p.formatY || String;
    var first = null;
    if (heat) first = cells.length ? { series: 0, point: 0 } : null;
    else series.some(function (s, i) { if ((s.points || []).length) { first = { series: i, point: 0 }; return true; } return false; });
    function holds(at) { return !!at && (heat ? at.point < cells.length : at.point < ((series[at.series] || {}).points || []).length); }
    var o = { stacked: p.stacked, formatX: formatX, formatY: formatY, onPoint: p.onPoint, focus: p.focus,
      pointName: p.pointName || function (s, x, y) { return x + ': ' + y; },
      shown: p.focus || (holds(shown[0]) ? shown[0] : null), stop: holds(stop[0]) ? stop[0] : first, show: shown[1], setStop: stop[1],
      step: function (at, key) {
        if (!heat) return chartStep(series, at, key);
        var c = chartStepCell(cells, at.point, key);
        return c === null ? null : { series: 0, point: c };
      } };
    var pad = { l: 44, r: 16, t: 12, b: 28 };
    var legend = series.length > 1 && !heat ? h('div', { className: 'ap-chart__legend' }, series.map(function (s, i) {
      return h('span', { key: i, className: 'ap-chart__key' }, h('i', chartSecond(i) ? { className: 'is-second', style: { color: chartColour(i) } } : { style: { background: chartColour(i) } }), s.name);
    })) : null;
    var body;
    if (table[0]) {
      var rows = [];
      series.forEach(function (s) { (s.points || []).forEach(function (pt, i) { rows.push({ key: s.name + i, cells: [s.name, formatX(pt.x), pt.label || formatY(pt.y)] }); }); });
      if (heat) rows = cells.map(function (c, i) { return { key: i, cells: [String(c.y), formatX(c.x), formatY(c.v)] }; });
      body = h(Table, { columns: [{ key: 's', label: heat ? (p.yLabel || labels.row || 'Row') : (labels.series || 'Series') }, { key: 'x', label: p.xLabel || labels.x || 'x' }, { key: 'y', label: heat ? (labels.value || 'Value') : (p.yLabel || labels.y || 'y'), align: 'end' }], rows: rows, maxHeight: H, 'aria-label': p['aria-label'] });
    } else {
      body = h('svg', { className: 'ap-chart__svg', width: W, height: H, viewBox: '0 0 ' + W + ' ' + H, role: 'group', 'aria-label': p['aria-label'] },
        heat ? heatMarks(cells, W, H, { l: 12 + 7 * cells.reduce(function (m, c) { return Math.max(m, String(c.y).length); }, 0), r: 8, t: 8, b: 24 }, o) : chartMarks(kind, series, W, H, pad, o));
    }
    return h('figure', { className: cx('ap-chart', p.className) },
      h('div', { className: 'ap-chart__head' }, has(p.title) ? h('span', { className: 'ap-chart__title' }, p.title) : h('span'), legend,
        h(Button, { size: 'xs', variant: 'plain', pressed: !!table[0], onClick: function () { table[1](!table[0]); } }, p.tableLabel || 'Show as table')),
      h('div', { ref: ref, className: 'ap-chart__plot' }, body),
      has(p.yLabel) && !table[0] && !heat ? h('span', { className: 'ap-chart__axislabel' }, p.yLabel) : null);
  }

  // The frame around an extension's own canvas component: the one place a picture is not the system's. A fine edge,
  // the extension's name in the corner while the pointer is over it, the focus inside; Escape gives the focus back.
  function CanvasFrame(p) {
    return h('div', { className: cx('ap-canvas', p.focused && 'is-focus', p.hovered && 'is-hover', p.className), style: { height: parseFloat(p.height) || 320 } },
      h('div', { className: 'ap-canvas__content' }, p.children),
      has(p.from) ? h('span', { className: 'ap-canvas__from' }, h(Icon, { name: 'extension', size: 12 }), p.from) : null,
      p.focused && has(p.escapeHint) ? h('span', { className: 'ap-canvas__hint' }, p.escapeHint) : null,
      p.resizing ? h('span', { className: 'ap-canvas__limit' }) : null);
  }

  // What an extension asks for, grouped as the screen hands them: each permission a Checkbox with the line that says
  // what it gives or allows, its name in mono; a write carries the pencil, one asked with a warning the alert. Short
  // lists show whole; a long one (more rows than foldAt) folds its groups: a group with a write, a warning or a new
  // permission opens, the rest show "n of m given" and a tick for all. Its words come in one object, `words`.
  function permRow(p, it) {
    var write = it.kind === 'write';
    return h('div', { key: it.id, className: cx('ap-perms__row', it.added && 'is-added') },
      p.readOnly ? h(Icon, { name: it.granted === false ? 'close' : 'check', className: 'ap-perms__mark' })
        : h(Checkbox, { checked: it.granted !== false, disabled: it.always, 'aria-label': it.label, onChange: function (v) { if (p.onChange) p.onChange(it.id, v); } }),
      h('div', { className: 'ap-perms__text' },
        h('span', { className: 'ap-perms__label' },
          write ? h(Icon, { name: 'pencil', size: 12, className: 'ap-perms__write' }) : it.warn ? h(Icon, { name: 'alert', size: 12, className: 'ap-perms__write' }) : null,
          it.label, it.added ? h('span', { className: 'ap-perms__new' }, p.words.newLabel || 'New') : null),
        has(it.line) ? h('span', { className: 'ap-perms__line' }, it.line) : null),
      h('span', { className: 'ap-perms__id ap-mono' }, it.id));
  }
  function permMatch(it, q) {
    return !q || [it.label, it.id, it.line].some(function (t) { return has(t) && String(t).toLowerCase().indexOf(q) >= 0; });
  }
  // An open group of a long list shows the rows that need a decision (writes, warned, new) and a button for the rest.
  function permShown(p, shown, key, every) {
    var some = !p.query && !every[0] && key.length > 0 && key.length < shown.length;
    var rows = (some ? key : shown).map(function (it) { return permRow(p, it); });
    if (!some) return rows;
    var n = shown.length - key.length;
    return rows.concat(h('div', { key: '_more', className: 'ap-perms__more' },
      h(Button, { variant: 'plain', size: 'sm', onClick: function () { every[1](true); } }, p.words.moreLabel ? p.words.moreLabel(n) : 'Show the other ' + n)));
  }
  function PermGroup(p) {
    var g = p.group, items = g.items || [];
    var key = items.filter(function (it) { return it.kind === 'write' || it.warn || it.added; });
    var st = useState(g.open !== undefined ? g.open : (!p.long || key.length > 0));
    var every = useState(false);
    var open = p.query ? true : st[0];
    var given = items.filter(function (it) { return it.granted !== false; }).length;
    var free = items.filter(function (it) { return !it.always; });
    var all = free.length && free.every(function (it) { return it.granted !== false; });
    var none = free.every(function (it) { return it.granted === false; });
    var shown = items.filter(function (it) { return permMatch(it, p.query); });
    if (p.query && !shown.length) return null;
    if (!p.long) return h('div', { className: 'ap-perms__group' }, has(g.title) ? h('span', { className: 'ap-perms__title' }, g.title) : null, shown.map(function (it) { return permRow(p, it); }));
    return h('div', { className: cx('ap-perms__group', 'ap-perms__group--fold', open && 'is-open') },
      h('div', { className: 'ap-perms__head' },
        p.readOnly || !free.length ? h('span', { className: 'ap-perms__mark' }) : h(Checkbox, { checked: all ? true : none ? false : 'mixed', 'aria-label': p.words.allLabel ? p.words.allLabel(g.title) : 'All of ' + g.title,
          onChange: function (v) { if (p.onChange) free.forEach(function (it) { p.onChange(it.id, v); }); } }),
        h('button', { type: 'button', className: 'ap-perms__fold ap-ring', 'aria-expanded': open, onClick: function () { st[1](!open); } },
          h(Icon, { name: open ? 'chevron-down' : 'chevron-right', size: 12 }), h('span', { className: 'ap-perms__title' }, g.title)),
        h('span', { className: 'ap-perms__given' }, p.words.givenLabel ? p.words.givenLabel(given, items.length) : given + ' of ' + items.length + ' given')),
      open ? h('div', { className: 'ap-perms__rows' }, permShown(p, shown, key, every)) : null);
  }
  function PermissionList(p) {
    var groups = Array.isArray(p.groups) ? p.groups : [];
    var words = p.words || {};
    var total = groups.reduce(function (n, g) { return n + (g.items || []).length; }, 0);
    var long = total > (p.foldAt || 12);
    var q = useState(p.defaultQuery || '');
    var query = long && p.findLabel ? q[0].trim().toLowerCase() : '';
    var rows = groups.map(function (g, gi) { return h(PermGroup, { key: g.title || gi, group: g, long: long, query: query, readOnly: p.readOnly, onChange: p.onChange, words: words }); });
    var found = query ? groups.reduce(function (n, g) { return n + (g.items || []).filter(function (it) { return permMatch(it, query); }).length; }, 0) : -1;
    return h('div', { className: cx('ap-perms', long && 'ap-perms--long', p.className), role: 'group', 'aria-label': p['aria-label'] },
      has(p.summary) ? h('div', { className: 'ap-perms__summary' }, p.summary) : null,
      long && p.findLabel ? h(Field, { search: true, 'aria-label': p.findLabel, placeholder: p.findLabel, value: q[0], onChange: q[1] }) : null,
      found === 0 ? h('span', { className: 'ap-perms__none' }, words.noneLabel || 'No permission matches') : null,
      rows);
  }

  // How much is known of who made an extension, the one mark wherever it is named: Not signed, Signed (by a key
  // trusted on first use), Verified publisher, Reviewed. A level is shown, never a judgement of the tool.
  var TRUST = {
    unsigned: { icon: 'alert', label: 'Not signed' },
    signed: { icon: 'key', label: 'Signed' },
    verified: { icon: 'shield', label: 'Verified publisher' },
    reviewed: { icon: 'check', label: 'Reviewed' },
    refused: { icon: 'close', label: 'Signed by someone else' },
    revoked: { icon: 'alert', label: 'Revoked' }
  };
  // The marketplace's index says verified-publisher; it is the same level.
  function trustLevel(level) { return level === 'verified-publisher' ? 'verified' : TRUST[level] ? level : 'unsigned'; }
  function TrustMark(p) {
    var level = trustLevel(p.level);
    var t = TRUST[level];
    return h('span', { className: cx('ap-trust', 'ap-trust--' + level, p.className), title: p.title },
      h(Icon, { name: t.icon, size: 12 }), h('span', null, p.label || t.label),
      has(p.detail) ? h('span', { className: 'ap-trust__detail' + (p.mono ? ' ap-mono' : '') }, p.detail) : null);
  }

  // An extension's own mark wherever the extension is named: an icon of the system by name, or the picture
  // its package carries (SVG or PNG, checked by the app, served from the app's own route). A picture that does
  // not load falls back to the system's icon. From 24 px up both sit on a tile, so a list of them lines up.
  var EXT_SIZES = [16, 20, 24, 32, 48, 64];
  function ExtensionIcon(p) {
    var size = parseFloat(p.size) || 16;
    if (EXT_SIZES.indexOf(size) < 0) size = 16;
    var broken = React.useState(false);
    var pic = has(p.src) && !p.failed && !broken[0];
    var tile = size >= 24;
    return h('span', {
      className: cx('ap-exticon', tile && 'ap-exticon--tile', pic && 'ap-exticon--pic', p.className),
      style: { width: size, height: size }, role: p.label ? 'img' : undefined, 'aria-label': p.label, 'aria-hidden': p.label ? undefined : true,
      title: p.title
    }, pic ? h('img', { src: p.src, alt: '', width: size, height: size, draggable: false, onError: function () { broken[1](true); } })
      : h(Icon, { name: p.name || 'extension', size: tile ? Math.round(size / 2) : size }));
  }

  // The app's chooser of a library folder or a library file, in a Dialog: the path as Breadcrumbs, a find Field for
  // large libraries, the rows as SidebarRows (a folder's icon or a file's thumbnail, its name, its count), and the
  // states of a tab. Go sends only what may be shown: the extension's scope, never what the never-send rules hold
  // back. One Tab stop in the rows; the keys of Windows Explorer's list: Up, Down, Home, End, Page Up and Page Down
  // pick; Right or Enter on a folder opens it (Enter chooses it when folders are chosen); Left or Backspace goes up;
  // Enter on a file chooses it; letters typed jump to the next name that starts with them; Ctrl+F goes to the find field.
  var CHOOSER_PAGE = 8;
  function chooserTyped(items, at, typed, ch) {
    var now = Date.now();
    var text = now - typed.at < 700 ? typed.text + ch : ch;
    typed.text = text; typed.at = now;
    var from = text.length === 1 ? at + 1 : Math.max(at, 0);
    for (var k = 0; k < items.length; k++) {
      var i = (from + k) % items.length;
      if (String(items[i].name).toLowerCase().indexOf(text) === 0) return i;
    }
    return -1;
  }
  function call(f, v) { if (f) f(v); return true; }
  // A key that opens, chooses or goes up: done, true; else false.
  function chooserAct(p, it, key) {
    var folder = it && it.kind !== 'file';
    if (key === 'ArrowRight' && folder) return call(p.onOpen, it.key);
    if (key === 'Enter' && it) return folder && p.pick === 'file' ? call(p.onOpen, it.key) : call(p.onChoose, it.key);
    if ((key === 'ArrowLeft' || key === 'Backspace') && list(p.crumbs).length > 1) return call(p.onUp);
    return false;
  }
  // A key that moves the pick: the row's index, or -1.
  function chooserMove(items, at, e, typed) {
    var to = tableStep(e.key, at, items.length, CHOOSER_PAGE);
    if (to < 0 && e.key.length === 1 && e.key !== ' ' && !e.ctrlKey && !e.altKey && !e.metaKey) to = chooserTyped(items, at, typed, e.key.toLowerCase());
    return to;
  }
  function chooserRow(p, it, i, at, onOpen) {
    var file = it.kind === 'file';
    var lead = file ? h('span', { className: cx('ap-chooser__thumb', it.tint === 'warm' && 'ap-chooser__thumb--warm'), 'aria-hidden': true }, has(it.src) ? h('img', { src: it.src, alt: '', draggable: false }) : null) : null;
    return h(SidebarRow, {
      key: it.key, icon: file ? undefined : 'folder', lead: lead, label: it.name, note: it.detail, count: it.count, muted: it.muted, title: it.title,
      pressed: it.key === p.value,
      press: { 'class': 'ap-chooser__row', key: it.key, tabIndex: i === Math.max(at, 0) ? 0 : -1, onDoubleClick: function () { onOpen(it); } },
      onClick: function () { if (p.onPick) p.onPick(it.key); }
    });
  }
  function chooserBody(p, items, at, words, onOpen) {
    var state = p.state || 'ready';
    if (state === 'loading') return h(TabState, { state: 'loading', title: words.loading || 'Loading' });
    if (state === 'failed') return h(LoadFailed, { title: words.failed || 'Could not read this folder', action: words.retry || 'Try again', onAction: p.onRetry }, words.failedDetail);
    if (state === 'none') return h(EmptyState, { plain: true, icon: 'search', title: words.none || 'Nothing matches' }, words.noneDetail);
    if (!items.length) return h(EmptyState, { plain: true, icon: p.pick === 'file' ? 'image' : 'folder', title: words.empty || (p.pick === 'file' ? 'No files here' : 'No folders here') }, words.emptyDetail);
    return items.map(function (it, i) { return chooserRow(p, it, i, at, onOpen); });
  }
  function Chooser(p) {
    var items = Array.isArray(p.items) ? p.items : [];
    var words = p.words || {};
    var box = React.useRef(null);
    var find = React.useRef(null);
    var typed = React.useRef({ text: '', at: 0 });
    var at = -1;
    items.forEach(function (it, i) { if (it.key === p.value) at = i; });
    function onOpen(it) { call(it.kind === 'file' ? p.onChoose : p.onOpen, it.key); }
    function onKeyDown(e) {
      if ((e.ctrlKey || e.metaKey) && (e.key === 'f' || e.key === 'F') && find.current) { e.preventDefault(); var input = find.current.querySelector('input'); if (input) input.focus(); return; }
      if (!box.current || !box.current.contains(e.target) || e.target.tagName === 'INPUT') return;
      if (chooserAct(p, items[at], e.key)) { e.preventDefault(); return; }
      var to = chooserMove(items, at, e, typed.current);
      if (to < 0) return;
      e.preventDefault();
      if (p.onPick) p.onPick(items[to].key);
      var row = box.current.querySelectorAll('.ap-chooser__row')[to];
      if (row) { row.focus(); if (row.scrollIntoView) row.scrollIntoView({ block: 'nearest' }); }
    }
    function onFindKey(e) {
      if (e.key === 'Escape' && p.query) { e.stopPropagation(); if (p.onQuery) p.onQuery(''); }
      if (e.key === 'ArrowDown' && box.current) { var first = box.current.querySelector('.ap-chooser__row'); if (first) { e.preventDefault(); first.focus(); } }
    }
    return h('div', { className: cx('ap-chooser', p.className), role: 'group', 'aria-label': p['aria-label'], onKeyDown: onKeyDown },
      h('div', { className: 'ap-chooser__top' },
        h(Breadcrumbs, { items: list(p.crumbs), onNavigate: p.onNavigate, badge: p.badge, 'aria-label': words.path || 'Where you are', className: 'ap-chooser__crumbs' }),
        has(p.findLabel) ? h('div', { ref: find, className: 'ap-chooser__find', onKeyDown: onFindKey }, h(Field, { search: true, 'aria-label': p.findLabel, placeholder: p.findLabel, value: p.query || '', onChange: p.onQuery || function () {} })) : null),
      h('div', { ref: box, className: cx('ap-chooser__list', (p.state && p.state !== 'ready' || !items.length) && 'is-state'), role: 'group', 'aria-label': words.list || (p.pick === 'file' ? 'Folders and files' : 'Folders'), 'aria-busy': p.state === 'loading' || undefined, style: p.rows ? { '--ap-chooser-rows': p.rows } : undefined },
        chooserBody(p, items, at, words, onOpen)),
      has(p.note) ? h('span', { className: 'ap-chooser__note' }, p.note) : null);
  }

  // An extension as the marketplace lists it (Browse, boards 207 and 208) or as it is installed here (board 224): its
  // mark, the name as the card's one press (its area covers the card), publisher and source, a line, the level of the
  // version it would install, at most one Status for how it stands here, and one quiet button that opens the review.
  // Layout card (the grid; size lg for Discover's gallery, with what it asks for), row (one line) or list (Installed:
  // a row with its switch).
  var LISTING = { installed: ['ok', null], update: ['idle', 'download'], revoked: ['danger', 'alert'], below: ['warn', null], needs: ['warn', null], off: ['idle', null], failed: ['danger', 'alert'] };
  function extAsks(asks) {
    var a = Array.isArray(asks) ? asks : [];
    if (!a.length) return null;
    return h('ul', { className: 'ap-extcard__asks' }, a.map(function (x, i) {
      var it = typeof x === 'string' ? { label: x } : x;
      return h('li', { key: i }, h(Icon, { name: it.icon || 'shield', size: 12 }), h('span', null, it.label));
    }));
  }
  function extToggle(t) {
    if (!t) return null;
    return h('span', { className: 'ap-extcard__toggle' }, h(Switch, { checked: !!t.checked, onChange: t.onChange, disabled: t.disabled, title: t.reason, 'aria-label': t.label }));
  }
  function ExtensionCard(p) {
    var layout = p.layout === 'row' || p.layout === 'list' ? p.layout : 'card';
    var lg = layout === 'card' && p.size === 'lg';
    var st = LISTING[p.state];
    var by = [p.publisher, p.source, p.version].filter(has).join(' \u00b7 ');
    var head = h('div', { className: 'ap-extcard__head' },
      h(ExtensionIcon, { name: p.icon, src: p.src, failed: p.failed, size: lg ? 64 : layout === 'card' ? 48 : 32 }),
      h('div', { className: 'ap-extcard__names' },
        h('button', { type: 'button', className: 'ap-extcard__open', onClick: p.onOpen }, p.name),
        has(by) ? h('span', { className: 'ap-extcard__by' }, by) : null));
    var foot = h('div', { className: 'ap-extcard__foot' },
      has(p.level) ? h(TrustMark, { level: p.level, label: p.levelLabel, detail: p.levelDetail, title: p.levelTitle, mono: p.level === 'signed' }) : null,
      st ? h('span', { className: 'ap-extcard__state' }, h(Status, { tone: st[0], icon: st[1] || undefined }, p.stateLabel)) : null,
      layout === 'list' ? extToggle(p.toggle) : null,
      p.action ? h('span', { className: 'ap-extcard__action' }, h(Button, Object.assign({ size: 'sm' }, p.actionState, { onClick: p.onAction }), p.action)) : null);
    return h('article', { className: cx('ap-extcard', layout !== 'card' && 'ap-extcard--' + layout, lg && 'ap-extcard--lg', p.muted && 'is-muted', p.focus && 'is-focus', p.className), 'aria-label': p.name },
      head, has(p.summary) ? h('span', { className: 'ap-extcard__line' }, p.summary) : null, lg ? extAsks(p.asks) : null, foot);
  }

  // One setting (board 215): the title with its hint under it, the one control at the row's right end; the words take
  // the width the row has. Raised on a section's panel, plain inside a Card. With controlId the title labels the control.
  function SettingRow(p) {
    var id = p.controlId;
    var hint = id ? id + '-hint' : undefined;
    var control = p.control;
    if (id && React.isValidElement(control)) control = React.cloneElement(control, { id: id, 'aria-describedby': has(p.hint) ? hint : undefined });
    return h('div', { className: cx('ap-setrow', p.variant === 'plain' ? 'ap-setrow--plain' : 'ap-setrow--raised', p.disabled && 'is-disabled', p.className), style: p.style },
      h('div', { className: 'ap-setrow__text' },
        id ? h('label', { className: 'ap-setrow__title', htmlFor: id }, p.title) : h('span', { className: 'ap-setrow__title' }, p.title),
        has(p.hint) ? h('span', { className: 'ap-setrow__hint', id: hint }, p.hint) : null,
        has(p.children) ? h('div', { className: 'ap-setrow__more' }, p.children) : null),
      control != null ? h('div', { className: 'ap-setrow__control' }, control) : null);
  }

  // A small line of figures over time, with no axes, beside the figure it follows: a metric's last day in About and
  // diagnostics (board 218). One ink, the last value a dot; `limit` a dashed line where a figure would matter.
  function Sparkline(p) {
    var v = (Array.isArray(p.values) ? p.values : []).map(Number).filter(function (n) { return isFinite(n); });
    var W = parseFloat(p.width) || 96, H = parseFloat(p.height) || 20, pad = 2;
    var label = p['aria-label'];
    if (!v.length) return h('span', { className: cx('ap-spark', 'ap-spark--empty', p.className), style: { width: W, height: H }, role: 'img', 'aria-label': label, title: p.title });
    var lo = has(p.min) ? Number(p.min) : Math.min.apply(null, v), hi = has(p.max) ? Number(p.max) : Math.max.apply(null, v);
    if (has(p.limit)) { lo = Math.min(lo, Number(p.limit)); hi = Math.max(hi, Number(p.limit)); }
    if (hi === lo) hi = lo + 1;
    var y = function (n) { return H - pad - (n - lo) / (hi - lo) * (H - 2 * pad); };
    var marks = [];
    if (has(p.limit)) marks.push(h('line', { key: 'l', className: 'ap-spark__limit', x1: 0, x2: W, y1: y(Number(p.limit)), y2: y(Number(p.limit)) }));
    if (p.kind === 'bars') {
      var bw = (W - 2 * pad) / v.length;
      v.forEach(function (n, i) { marks.push(h('rect', { key: i, className: 'ap-spark__bar', x: pad + i * bw, y: y(n), width: Math.max(1, bw - 1), height: Math.max(1, H - pad - y(n)) })); });
    } else {
      var x = function (i) { return v.length === 1 ? W - pad : pad + i * (W - 2 * pad) / (v.length - 1); };
      marks.push(h('polyline', { key: 'p', className: 'ap-spark__line', points: v.map(function (n, i) { return x(i).toFixed(1) + ',' + y(n).toFixed(1); }).join(' ') }));
      marks.push(h('circle', { key: 'd', className: 'ap-spark__dot', cx: x(v.length - 1), cy: y(v[v.length - 1]), r: 2 }));
    }
    return h('svg', { className: cx('ap-spark', has(p.tone) && 'ap-spark--' + p.tone, p.className), width: W, height: H, viewBox: '0 0 ' + W + ' ' + H, role: 'img', 'aria-label': label },
      has(p.title) ? h('title', null, p.title) : null, marks);
  }

  // A picture's layout at a low resolution, colour ignored: each cell how much edge it holds, darker for more. A sketch
  // and its painted render share it where their colours do not (board 221). `marked` outlines the cells two pictures differ in.
  function LayoutMap(p) {
    var cells = Array.isArray(p.cells) ? p.cells : [];
    var side = parseInt(p.side, 10) || Math.max(1, Math.round(Math.sqrt(cells.length)));
    var size = parseFloat(p.size) || 96;
    var marked = Array.isArray(p.marked) ? p.marked : [];
    var grid = h('span', { className: 'ap-layoutmap__grid', style: { width: size, height: size, gridTemplateColumns: 'repeat(' + side + ', minmax(0, 1fr))' }, role: 'img', 'aria-label': p['aria-label'] },
      cells.map(function (c, i) {
        var pc = Math.round(Math.max(0, Math.min(1, Number(c) || 0)) * 100);
        return h('span', { key: i, className: cx('ap-layoutmap__cell', marked.indexOf(i) >= 0 && 'is-marked'), style: { background: 'color-mix(in srgb, var(--text, #151515) ' + pc + '%, var(--panel, #ffffff))' } });
      }));
    if (!has(p.caption)) return h('span', { className: cx('ap-layoutmap', p.className) }, grid);
    return h('figure', { className: cx('ap-layoutmap', p.className) }, grid, h('figcaption', { className: 'ap-layoutmap__caption' }, p.caption));
  }

  // A picture seen whole over the window, as the site's screenshots are: fitted, or at its own size (100%), the stage
  // scrolling and a drag moving it; a press on the picture turns between the two. F is Fit, 1 is 100%; Escape closes.
  function Lightbox(p) {
    var w = parseFloat(p.width) || 0, ht = parseFloat(p.height) || 0;
    var actual = useValue(p.actual, false, p.onActual);
    var stage = React.useRef(null), drag = React.useRef(null), moved = React.useRef(false);
    var panning = useState(false);
    var fit = p.fitLabel || 'Fit', full = p.actualLabel || '100%';
    function down(e) {
      if (!actual[0] || e.button !== 0 || !stage.current) return;
      drag.current = { x: e.clientX, y: e.clientY, l: stage.current.scrollLeft, t: stage.current.scrollTop };
      moved.current = false;
    }
    function move(e) {
      var d = drag.current;
      if (!d || !stage.current) return;
      var dx = e.clientX - d.x, dy = e.clientY - d.y;
      if (Math.abs(dx) + Math.abs(dy) > 3) { moved.current = true; panning[1](true); }
      stage.current.scrollLeft = d.l - dx;
      stage.current.scrollTop = d.t - dy;
    }
    function up() { drag.current = null; panning[1](false); }
    function press() { if (moved.current) { moved.current = false; return; } actual[1](!actual[0]); }
    function key(e) {
      if (e.key === 'Escape' && p.onClose) { e.preventDefault(); p.onClose(); }
      else if (e.key === 'f' || e.key === 'F') actual[1](false);
      else if (e.key === '1') actual[1](true);
    }
    var size = actual[0] && w && ht ? { width: w, height: ht } : {};
    return h('div', { className: cx('ap-lightbox', p.className), role: 'dialog', 'aria-modal': true, 'aria-label': p.title || p.alt, onKeyDown: key, style: p.style },
      h('div', { className: 'ap-lightbox__head' },
        h('span', { className: 'ap-lightbox__title' }, p.title || p.alt),
        h(SegmentedControl, { options: [{ value: 'fit', label: fit }, { value: 'actual', label: full }], value: actual[0] ? 'actual' : 'fit', onChange: function (v) { actual[1](v === 'actual'); }, 'aria-label': p.sizeLabel }),
        h(Button, { variant: 'plain', icon: 'close', iconOnly: true, 'aria-label': p.closeLabel || 'Close', title: p.closeLabel || 'Close', onClick: p.onClose })),
      h('div', { ref: stage, className: cx('ap-lightbox__stage', actual[0] && 'is-actual', panning[0] && 'is-panning'), tabIndex: 0, 'aria-label': p.alt,
        onMouseDown: down, onMouseMove: move, onMouseUp: up, onMouseLeave: up, onClick: press,
        onKeyDown: function (e) { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); actual[1](!actual[0]); } } },
        p.src ? h('img', Object.assign({ src: p.src, alt: p.alt || '', className: 'ap-lightbox__img', draggable: false }, size))
          : h('div', { className: 'ap-lightbox__img', role: 'img', 'aria-label': p.alt, style: Object.assign({ background: p.tone || 'var(--raised, #f2f2f2)', aspectRatio: (w || 16) + ' / ' + (ht || 9) }, actual[0] && w && ht ? { width: w, height: ht } : { width: '100%' }) })),
      has(p.caption) ? h('span', { className: 'ap-lightbox__caption' }, p.caption) : null);
  }

  window.AtelierPaper = {
    Button: Button, SegmentedControl: SegmentedControl, Switch: Switch, Checkbox: Checkbox, Slider: Slider, PlayerBar: PlayerBar, Picker: Picker, Field: Field, Chip: Chip,
    Tabs: Tabs, Breadcrumbs: Breadcrumbs, SidebarRow: SidebarRow, Menu: Menu, IconPicker: IconPicker, GridTile: GridTile, FolderTile: FolderTile, ListRow: ListRow, Table: Table, Marked: Marked,
    Badge: Badge, Status: Status, Progress: Progress, Icon: Icon, Banner: Banner, SelectionBar: SelectionBar,
    Toast: Toast, Dialog: Dialog, EmptyState: EmptyState, Disclosure: Disclosure, PropertyList: PropertyList,
    StatusBar: StatusBar, Heading: Heading, DownloadRow: DownloadRow, LicenceBlock: LicenceBlock, RelationList: RelationList,
    ToastHost: ToastHost, Popover: Popover, MenuButton: MenuButton, MediumBadge: MediumBadge, SourceChip: SourceChip, JobCard: JobCard,
    DropTarget: DropTarget, DragHint: DragHint, TabState: TabState, LoadFailed: LoadFailed, Swatch: Swatch, PaletteStrip: PaletteStrip, Palette: Palette,
    InlineError: InlineError, KeyHints: KeyHints, ReorderList: ReorderList, Card: Card, Facts: Facts, Snippet: Snippet, Prose: Prose,
    Article: Article, Callout: Callout, Figure: Figure, PageNav: PageNav, Wordmark: Wordmark, SiteHeader: SiteHeader, SiteFooter: SiteFooter, FeatureBlock: FeatureBlock, DownloadButton: DownloadButton,
    FaceBox: FaceBox, FaceCutout: FaceCutout, Strip: Strip, TitleBar: TitleBar,
    Reveal: Reveal, TileWall: TileWall, Showcase: Showcase, FeatureTiles: FeatureTiles, PlayButton: PlayButton, ScrollStory: ScrollStory, TryDemo: TryDemo,
    BlockFrame: BlockFrame, ImageMap: ImageMap, Chart: Chart, CanvasFrame: CanvasFrame, PermissionList: PermissionList, TrustMark: TrustMark, ExtensionIcon: ExtensionIcon, Chooser: Chooser, ExtensionCard: ExtensionCard, SettingRow: SettingRow, Sparkline: Sparkline, LayoutMap: LayoutMap, Lightbox: Lightbox
  };
})();
