/* @ds-bundle: {"format":4,"namespace":"AtelierPaper","components":[{"name":"Button"},{"name":"SegmentedControl"},{"name":"Switch"},{"name":"Checkbox"},{"name":"Slider"},{"name":"Picker"},{"name":"Field"},{"name":"Chip"},{"name":"Tabs"},{"name":"Breadcrumbs"},{"name":"SidebarRow"},{"name":"Menu"},{"name":"GridTile"},{"name":"FolderTile"},{"name":"ListRow"},{"name":"GroupHeader"},{"name":"PropertyList"},{"name":"Disclosure"},{"name":"Badge"},{"name":"Status"},{"name":"StatusPill"},{"name":"Progress"},{"name":"Icon"},{"name":"Banner"},{"name":"SelectionBar"},{"name":"Toast"},{"name":"Dialog"},{"name":"EmptyState"}]} */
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
    lock: [['rect', { x: 3.5, y: 7.5, width: 9, height: 6, rx: 1.5 }], ['path', { d: 'M5.5 7.5V5.5a2.5 2.5 0 0 1 5 0v2' }]],
    tag: [['path', { d: 'M2.5 2.5h5l6 6-5 5-6-6z' }], ['circle', { cx: 5.5, cy: 5.5, r: 0.8 }]],
    image: [['rect', { x: 2, y: 3, width: 12, height: 10, rx: 1.5 }], ['path', { d: 'M2 11l3.5-3.5L8.5 10.5l2-2L14 12' }]],
    trash: [['path', { d: 'M3 4.5h10M6.5 4.5V3h3v1.5M4.5 4.5l.5 8.5h6l.5-8.5' }]]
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
    return h('button', {
      type: p.type || 'button', disabled: p.disabled, onClick: p.onClick, 'aria-label': p['aria-label'], title: p.title,
      className: cx('ap-btn', 'ap-btn--' + variant, p.size === 'sm' && 'ap-btn--sm', p.size === 'xs' && 'ap-btn--xs', p.iconOnly && 'ap-btn--icon',
        p.shape === 'round' && 'ap-btn--round', p.muted && 'is-muted', p.focused && 'ap-focus', p.className)
    }, p.icon ? h(Icon, { name: p.icon }) : null, p.iconOnly ? null : p.children);
  }

  function SegmentedControl(p) {
    var opts = list(p.options).map(function (o) { return typeof o === 'string' ? { value: o, label: o } : o; });
    var st = useValue(p.value, p.defaultValue !== undefined ? p.defaultValue : (opts[0] && opts[0].value), p.onChange);
    return h('div', { className: cx('ap-seg', p.fill && 'ap-seg--fill', p.className), role: 'group', 'aria-label': p['aria-label'] },
      opts.map(function (o) {
        return h('button', { key: o.value, type: 'button', 'aria-pressed': o.value === st[0], onClick: function () { st[1](o.value); } }, o.label);
      }));
  }

  function Switch(p) {
    var st = useValue(p.checked, !!p.defaultChecked, p.onChange);
    return h('button', {
      type: 'button', role: 'switch', 'aria-checked': !!st[0], 'aria-label': p['aria-label'], disabled: p.disabled,
      className: cx('ap-switch', p.className), onClick: function () { st[1](!st[0]); }
    }, h('span', { className: 'ap-switch__track' }, h('span', { className: 'ap-switch__knob' })), p.label || p.children ? h('span', null, p.label || p.children) : null);
  }

  function Checkbox(p) {
    var st = useValue(p.checked, !!p.defaultChecked, p.onChange);
    return h('button', {
      type: 'button', role: 'checkbox', 'aria-checked': !!st[0], 'aria-label': p['aria-label'], disabled: p.disabled,
      className: cx('ap-check', p.className), onClick: function () { st[1](!st[0]); }
    }, h('span', { className: 'ap-check__box' }, st[0] ? h(Icon, { name: 'check', size: 12 }) : null), p.label || p.children ? h('span', null, p.label || p.children) : null);
  }

  function Slider(p) {
    var input = { type: 'range', min: p.min || 0, max: p.max || 100, step: p.step, 'aria-label': p['aria-label'] || p.label };
    if (p.onChange) { input.value = p.value; input.onChange = function (e) { p.onChange(Number(e.target.value)); }; }
    else input.defaultValue = p.value !== undefined ? p.value : p.defaultValue;
    return h('label', { className: cx('ap-slider', p.className) }, p.label ? h('span', null, p.label) : null, h('input', input));
  }

  function Picker(p) {
    return h('button', { type: 'button', className: cx('ap-picker', p.fill && 'ap-picker--fill', p.size === 'lg' && 'ap-picker--lg', p.className), onClick: p.onClick, 'aria-haspopup': 'listbox' },
      p.label ? h('span', { className: 'ap-picker__label' }, p.label) : null,
      h('span', { className: cx('ap-picker__value', p.mono && 'ap-mono') }, p.value || p.children),
      h(Icon, { name: 'chevron-down', size: 12 }));
  }

  function Field(p) {
    var input = { className: 'ap-field__input', placeholder: p.placeholder, spellCheck: p.spellcheck, 'aria-label': p.label ? undefined : (p['aria-label'] || p.placeholder), 'aria-invalid': p.error ? true : undefined };
    if (!p.multiline) input.type = p.type || 'text';
    if (p.onChange) { input.value = p.value || ''; input.onChange = function (e) { p.onChange(e.target.value); }; }
    else input.defaultValue = p.value !== undefined ? p.value : p.defaultValue;
    var icon = p.icon || (p.search ? 'search' : null);
    return h('div', { className: cx('ap-field', p.className) }, h('label', { className: 'ap-field__main' },
      p.label ? h('span', { className: 'ap-field__label' }, p.label) : null,
      h('span', { className: cx('ap-field__well', (p.search || p.rounded) && 'ap-field__well--search', p.size === 'lg' && 'ap-field__well--lg', p.multiline && 'ap-field__well--multi', p.ground === 'panel' && 'ap-field__well--panel', p.error && 'is-error', p.focused && 'is-focus') },
        icon ? h(Icon, { name: icon }) : null,
        p.children,
        h(p.multiline ? 'textarea' : 'input', input),
        p.keyHint ? h('span', { className: 'ap-badge ap-badge--key' }, p.keyHint) : null)),
      p.error ? h('span', { className: 'ap-field__error' }, p.error) : p.hint ? h('span', { className: 'ap-field__hint' }, p.hint) : null);
  }

  function Chip(p) {
    var variant = p.variant || 'tag';
    return h('span', { className: cx('ap-chip', 'ap-chip--' + variant, p.muted && 'is-muted', p.className) },
      p.children,
      has(p.count) ? h('span', { className: 'ap-chip__conf' }, p.count) : null,
      has(p.confidence) ? h('span', { className: 'ap-chip__conf' }, p.confidence + '%') : null,
      p.onRemove || p.removable ? h('button', { type: 'button', className: 'ap-chip__x', 'aria-label': p.removeLabel || 'Remove tag', onClick: p.onRemove }, h(Icon, { name: 'close', size: 10 })) : null);
  }

  function Badge(p) {
    return h('span', { className: cx('ap-badge', 'ap-badge--' + (p.variant || 'count'), p.className) }, p.children);
  }

  function Status(p) {
    return h('span', { className: cx('ap-status', 'ap-status--' + (p.tone || 'idle'), p.className) }, h('i', { 'aria-hidden': true }), p.children);
  }

  function StatusPill(p) {
    return h('div', { className: cx('ap-pill', 'ap-pill--' + (p.tone || 'idle'), p.ground === 'raised' && 'ap-pill--raised', p.className), role: 'status' },
      p.icon ? h(Icon, { name: p.icon, size: 12 }) : null,
      p.onOpen ? h('button', { type: 'button', className: 'ap-pill__open', onClick: p.onOpen }, p.children) : h('span', null, p.children),
      p.action ? h('button', { type: 'button', className: 'ap-pill__action', onClick: p.onAction }, p.action) : null);
  }

  function Tabs(p) {
    var items = list(p.items).map(function (t) { return typeof t === 'object' ? t : { value: t, label: t }; });
    var st = useValue(p.value, p.defaultValue !== undefined ? p.defaultValue : (items[0] && items[0].value), p.onChange);
    return h('div', { className: cx('ap-tabs', p.className), role: 'tablist', 'aria-label': p['aria-label'] },
      items.map(function (t) {
        var on = t.value === st[0];
        return h('div', { key: t.value, className: cx('ap-tab', on && 'is-active'), role: 'presentation' },
          h('button', { type: 'button', role: 'tab', 'aria-selected': on, className: 'ap-tab__label', onClick: function () { st[1](t.value); } }, t.label),
          on ? h('button', { type: 'button', className: 'ap-tab__x', 'aria-label': p.closeLabel || 'Close tab', onClick: function () { if (p.onClose) p.onClose(t.value); } }, h(Icon, { name: 'close', size: 10 })) : null);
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
    return h('button', {
      type: 'button', onClick: p.onClick, title: p.title, 'aria-current': p.current ? 'page' : undefined,
      className: cx('ap-row', p.current && 'is-current', p.hovered && 'is-hover', p.muted && 'is-muted', p.className),
      style: level ? { paddingLeft: 10 + 16 * level } : undefined
    }, p.icon ? h(Icon, { name: p.icon }) : null,
      h('span', { className: 'ap-row__label' }, p.label || p.children),
      p.note ? h('span', { className: 'ap-row__note' }, p.note) : null,
      has(p.count) ? h('span', { className: p.alert ? 'ap-badge ap-badge--alert' : 'ap-row__count' }, p.count) : null);
  }

  function Menu(p) {
    var items = list(p.items);
    var ref = React.useRef(null);
    React.useEffect(function () {
      var first = p.autoFocus && ref.current ? ref.current.querySelector('button:not(:disabled)') : null;
      if (first) first.focus();
    }, []);
    return h('div', { ref: ref, className: cx('ap-menu', p.className), role: 'menu', 'aria-label': p['aria-label'], onKeyDown: function (e) { if (e.key === 'Escape' && p.onClose) p.onClose(); } },
      items.map(function (it, i) {
        if (it === '-' || (it && it.divider)) return h('hr', { key: i });
        var o = typeof it === 'string' ? { label: it } : it;
        return h('button', {
          key: i, type: 'button', role: 'menuitem', disabled: o.disabled,
          className: cx(o.active && 'is-active', o.danger && 'is-danger'),
          onClick: function () { if (p.onSelect) p.onSelect(o.value !== undefined ? o.value : o.label); }
        }, h('span', null, o.label), o.hint ? h('kbd', null, o.hint) : null);
      }));
  }

  function GridTile(p) {
    var state = p.state || 'default';
    var kind = has(p.kind) || has(p.icon);
    var flat = state === 'loading' || state === 'error' || kind;
    var style = {};
    if (has(p.height)) style.height = parseFloat(p.height); else style.aspectRatio = p.ratio || '3 / 4';
    if (p.tone && !flat) style.background = p.tone;
    return h('div', { className: cx('ap-tile', 'ap-tile--' + state, kind && 'ap-tile--kind', p.className), title: p.title, onDoubleClick: p.onDblClick },
      h('div', { className: 'ap-tile__img', style: style },
        p.src && !flat ? h('img', { src: p.src, alt: p.alt || '', onError: p.onPictureError }) : null,
        flat ? null : p.children,
        state === 'error' ? h('span', null, p.reason || 'No preview') : null,
        state !== 'error' && has(p.icon) ? h('img', { className: 'ap-tile__icon', src: p.icon, alt: '', onError: p.onIconError }) : null,
        state !== 'error' && has(p.kind) ? h('span', { className: 'ap-mono' }, p.kind) : null,
        p.badge ? h('span', { className: 'ap-tile__badge' }, p.badge) : null),
      p.name ? h('span', { className: 'ap-tile__name' }, p.name) : null,
      p.label ? h('span', { className: 'ap-tile__label' }, p.label) : null);
  }

  function FolderTile(p) {
    var own = p.onClick ? { type: 'button', onClick: p.onClick } : {};
    return h(p.onClick ? 'button' : 'div', Object.assign({ className: cx('ap-folder', p.selected && 'is-selected', p.className), title: p.title }, own),
      h('svg', { width: 22, height: 18, viewBox: '0 0 22 18', fill: 'none', stroke: 'currentColor', strokeWidth: 1.5, strokeLinejoin: 'round', 'aria-hidden': true }, h('path', { d: 'M1 3h7l2 2h11v12H1z' })),
      h('span', { className: 'ap-folder__text' }, h('span', { className: 'ap-folder__name' }, p.name || p.children), has(p.count) ? h('span', { className: 'ap-mono ap-folder__count' }, p.count) : null));
  }

  function ListRow(p) {
    var cells = list(p.cells);
    return h('div', {
      className: cx('ap-lrow', p.header && 'is-header', p.selected && 'is-selected', p.muted && 'is-muted', p.className),
      style: { gridTemplateColumns: p.columns || 'minmax(0, 3fr) minmax(0, 1fr) minmax(0, 1fr)' }, role: 'row'
    }, cells.map(function (c, i) {
      var o = typeof c === 'string' || typeof c === 'number' ? { text: c } : c;
      if (!p.header) return h('span', { key: i, role: 'cell', className: cx(o.mono && 'ap-mono') }, o.text);
      return h('span', { key: i, role: 'columnheader', 'aria-sort': o.sort, className: cx(o.mono && 'ap-mono') },
        o.onClick ? h('button', { type: 'button', className: 'ap-lrow__sort', onClick: o.onClick }, o.text) : o.text);
    }));
  }

  function Progress(p) {
    var max = parseFloat(p.max) || 100;
    var val = parseFloat(p.value) || 0;
    var pct = Math.max(0, Math.min(100, (val / max) * 100));
    return h('div', { className: cx('ap-progress', p.tone === 'warn' && 'ap-progress--warn', p.className) },
      h('div', { className: 'ap-progress__track', role: 'progressbar', 'aria-valuenow': val, 'aria-valuemin': 0, 'aria-valuemax': max, 'aria-label': p['aria-label'] || p.label || p.children },
        h('i', { style: { width: pct + '%' } })),
      p.label || p.children ? h('span', { className: 'ap-progress__label' }, p.label || p.children) : null);
  }

  function Banner(p) {
    return h('div', { className: cx('ap-banner', p.tone && p.tone !== 'info' && 'ap-banner--' + p.tone, p.className), role: p.tone === 'danger' ? 'alert' : 'status' },
      h('span', { className: 'ap-banner__text' }, p.title ? h('strong', null, p.title + ' ') : null, p.children),
      p.action ? h(Button, { size: 'sm', variant: p.primary ? 'primary' : 'quiet', onClick: p.onAction }, p.action) : null);
  }

  function SelectionBar(p) {
    return h('div', { className: cx('ap-selbar', p.className), role: 'toolbar', 'aria-label': p['aria-label'] || 'Selection' },
      h('span', { className: 'ap-selbar__summary' }, p.summary),
      p.detail ? h('span', { className: 'ap-mono' }, p.detail) : null,
      h('span', { className: 'ap-selbar__actions' }, p.children));
  }

  function Toast(p) {
    return h('div', { className: cx('ap-toast', p.className), role: 'status' },
      h('span', null, p.children),
      p.action ? h('button', { type: 'button', className: 'ap-toast__action', onClick: p.onAction }, p.action) : null);
  }

  function Dialog(p) {
    return h('div', { className: cx('ap-dialog', p.className), role: 'dialog', 'aria-modal': true, 'aria-label': p.title, onKeyDown: function (e) { if (e.key === 'Escape' && p.onClose) p.onClose(); } },
      h('span', { className: 'ap-dialog__title' }, p.title),
      p.children ? h('div', { className: 'ap-dialog__body' }, p.children) : null,
      h('div', { className: 'ap-dialog__actions' },
        p.cancel === false || p.cancel === 'none' ? null : h(Button, { onClick: p.onCancel }, p.cancel || 'Cancel'),
        p.confirm ? h(Button, { variant: 'primary', onClick: p.onConfirm }, p.confirm) : null));
  }

  function EmptyState(p) {
    return h('div', { className: cx('ap-empty', p.plain && 'ap-empty--plain', p.className) },
      p.icon ? h(Icon, { name: p.icon, size: 24 }) : null,
      h('span', { className: 'ap-empty__title' }, p.title),
      p.children ? h('span', { className: 'ap-empty__body' }, p.children) : null,
      p.action ? h(Button, { size: 'sm', onClick: p.onAction }, p.action) : null);
  }

  function Disclosure(p) {
    var st = useValue(p.open, !!p.defaultOpen, p.onToggle);
    var open = !!st[0];
    var end = !open && has(p.summary) || p.action;
    return h('section', { className: cx('ap-disclosure', open && 'is-open', p.className) },
      h('div', { className: 'ap-disclosure__head' },
        h('button', { type: 'button', className: 'ap-disclosure__toggle', 'aria-expanded': open, onClick: function () { st[1](!open); } },
          h(Icon, { name: open ? 'chevron-down' : 'chevron-right' }),
          h('span', { className: 'ap-disclosure__title' }, p.title)),
        end ? h('span', { className: 'ap-disclosure__end' },
          !open && has(p.summary) ? h('span', { className: 'ap-disclosure__summary' }, p.summary) : null,
          p.action ? h(Button, { size: 'sm', onClick: p.onAction }, p.action) : null) : null),
      open && p.children ? h('div', { className: 'ap-disclosure__body' }, p.children) : null);
  }

  function GroupHeader(p) {
    var cls = cx('ap-group', p.sticky && 'ap-group--sticky', p.onClick && 'ap-group--button', p.className);
    var kids = [
      h('span', { key: 'n', className: 'ap-group__name' }, p.name || p.children),
      has(p.count) ? h('span', { key: 'c', className: 'ap-badge ap-badge--count' }, p.count) : null,
      p.note ? h('span', { key: 'o', className: 'ap-group__note' }, p.note) : null
    ];
    if (p.onClick) return h('button', { type: 'button', className: cls, title: p.title, onClick: p.onClick }, kids);
    return h('div', { className: cls, title: p.title }, kids);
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

  window.AtelierPaper = {
    Button: Button, SegmentedControl: SegmentedControl, Switch: Switch, Checkbox: Checkbox, Slider: Slider, Picker: Picker, Field: Field, Chip: Chip,
    Tabs: Tabs, Breadcrumbs: Breadcrumbs, SidebarRow: SidebarRow, Menu: Menu, GridTile: GridTile, FolderTile: FolderTile, ListRow: ListRow,
    Badge: Badge, Status: Status, StatusPill: StatusPill, Progress: Progress, Icon: Icon, Banner: Banner, SelectionBar: SelectionBar,
    Toast: Toast, Dialog: Dialog, EmptyState: EmptyState, Disclosure: Disclosure, GroupHeader: GroupHeader, PropertyList: PropertyList
  };
})();
