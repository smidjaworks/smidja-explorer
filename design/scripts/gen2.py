import os, re, sys, shutil

from mdtables import align

root = sys.argv[1]
comp = os.path.join(root, "project", "components")

T = {
    "bg": "var(--bg, #e7e7e7)", "panel": "var(--panel, #ffffff)", "raised": "var(--raised, #f2f2f2)",
    "chip": "var(--chip, #e6e6e6)", "line": "var(--line, #c4c4c4)", "text": "var(--text, #151515)",
    "mute": "var(--mute, #5a5a5a)", "accent": "var(--accent, #151515)", "on": "var(--on-accent, var(--on, #ffffff))",
    "warn": "var(--warn, #8a5a00)", "ok": "var(--ok, #1f7a45)", "danger": "var(--danger, #b3261e)",
    "rsm": "var(--radius-sm, 6px)", "rmd": "var(--radius-md, 8px)", "rlg": "var(--radius-lg, 10px)",
    "pill": "var(--radius-pill, 999px)", "ctlsm": "var(--control-sm, 28px)", "ctl": "var(--control, 32px)",
    "rowh": "var(--row, 32px)", "rowtall": "var(--row-tall, 56px)", "mono": 'var(--font-mono, "Geist Mono", ui-monospace, Consolas, monospace)',
    "cool": "var(--thumb-cool, #6b7f93)", "warm": "var(--thumb-warm, #8c7767)",
    "mark": "var(--mark, #d4d4d4)",
    "ring": "var(--ring, 0 0 0 2px var(--panel, #ffffff), 0 0 0 4px var(--accent, #151515))",
    "ringin": "var(--ring-inset, 2px solid var(--accent, #151515))",
    "sfloat": "var(--shadow-float, 0 0 0 1px var(--line, #c4c4c4), 0 8px 24px rgba(0, 0, 0, 0.14))",
    "sdialog": "var(--shadow-dialog, 0 0 0 1px var(--line, #c4c4c4), 0 16px 40px rgba(0, 0, 0, 0.18))",
    "stoast": "var(--shadow-toast, 0 6px 20px rgba(0, 0, 0, 0.18))",
    "shalf": "var(--space-half, 2px)", "sone": "var(--space-1, 4px)", "stwo": "var(--space-2, 8px)", "sthree": "var(--space-3, 12px)",
    "sfour": "var(--space-4, 16px)", "shead": "var(--space-heading, 16px)", "ctlxs": "var(--control-xs, 24px)",
    "tabmin": "var(--tab-min, 72px)", "tabmax": "var(--tab-max, 220px)", "colxs": "var(--column-xs, 160px)",
    "cut": "var(--opacity-cut, 0.45)", "mquick": "var(--motion-quick, 120ms ease-out)",
    "mreveal": "var(--motion-reveal, 360ms cubic-bezier(0.2, 0, 0, 1))", "mstagger": "var(--motion-stagger, 60ms)",
    "mcross": "var(--motion-crossfade, 400ms ease-in-out)", "mdrift": "var(--motion-drift, 120s)", "mturn": "var(--motion-turn, 6s)",
    "rise": "var(--reveal-rise, 16px)", "storystep": "var(--story-step, 70vh)", "storytop": "var(--story-top, 96px)", "storyzoom": "var(--story-zoom, 1.8)", "storyblur": "var(--story-blur, 72px)", "storyglow": "var(--opacity-glow, 0.8)", "thumblg": "var(--thumb-lg, 240px)", "pside": "var(--panel-side, 360px)", "mlens": "var(--motion-lens, 700ms cubic-bezier(0.2, 0, 0, 1))", "thumbmd": "var(--thumb-md, 120px)", "sixx": "var(--space-6, 24px)",
    "mtext": "var(--measure-text, 680px)", "meas": "var(--measure, 820px)", "smax": "var(--site-max, 1200px)", "ssix": "var(--space-6, 24px)", "colmd": "var(--column-md, 320px)",
    "capw": "var(--caption-w, 46px)", "caph": "var(--caption-h, 36px)", "capend": "var(--caption-end, 360px)", "capdrag": "var(--caption-drag, 120px)",
    "cdash": "var(--chart-dash, 5px)", "hair": "var(--stroke, 1px)", "strong": "var(--stroke-strong, 2px)",
    "lraised": "var(--layer-raised, 1)", "ldrop": "var(--layer-drop, 4)", "lfloat": "var(--layer-float, 10)", "ltoast": "var(--layer-toast, 20)", "ldrag": "var(--layer-drag, 30)",
}

CSS = r"""/* Atelier Paper components. Every value comes from a token, with the Paper value as fallback. */
.ap-icon{flex:none;display:block}
.ap-mono{font-family:$mono;font-size:12px}
.ap-focus,.ap-ring:focus-visible,.ap-ring.is-focus,.ap-btn:focus-visible,.ap-seg button:focus-visible,.ap-switch:focus-visible,.ap-check:focus-visible,.ap-row:focus-visible,.ap-picker:focus-visible,.ap-crumb:focus-visible,.ap-folder:focus-visible,.ap-pill__action:focus-visible,.ap-pill__open:focus-visible,.ap-tab__label:focus-visible,.ap-tab.is-focus .ap-tab__label,.ap-tab__x:focus-visible,.ap-menu button:focus-visible,.ap-lrow__sort:focus-visible,.ap-disclosure__toggle:focus-visible,.ap-iconpick button:focus-visible,.ap-chip__press:focus-visible,.ap-chip__menu:focus-visible,.ap-rel__row:focus-visible,.ap-lrow__press:focus-visible,.ap-reorder__press:focus-visible,.ap-film__thumb:focus-visible{outline:0;box-shadow:$ring}

.ap-btn{display:inline-flex;align-items:center;justify-content:center;gap:6px;height:$ctl;padding:0 12px;border:0;border-radius:$rsm;background:$chip;color:$text;font:inherit;white-space:nowrap;cursor:pointer}
.ap-btn--primary{padding:0 14px;background:$accent;color:$on;font-weight:600}
.ap-btn--plain{background:transparent}
.ap-btn--plain:hover{background:$chip}
.ap-btn--danger{color:$danger;font-weight:600}
.ap-btn--sm{height:$ctlsm;padding:0 10px}
.ap-btn--icon{width:$ctl;padding:0}
.ap-btn--icon.ap-btn--sm{width:$ctlsm}
.ap-btn--xs{height:24px;padding:0 8px}
.ap-btn--icon.ap-btn--xs{width:24px;padding:0}
.ap-btn--round{width:44px;height:44px;padding:0;border-radius:22px;background:$panel;box-shadow:0 0 0 1px $line}
.ap-btn.is-muted{color:$mute}
.ap-btn[aria-pressed=true]{background:$chip;color:$text;font-weight:600}
.ap-btn:disabled,.ap-btn[aria-disabled=true]{background:$raised;color:$line;cursor:default}
.ap-btn__busy{flex:none;width:12px;height:12px;border-radius:50%;border:1.5px solid currentColor;border-right-color:transparent;animation:ap-spin 0.8s linear infinite}
@keyframes ap-spin{to{transform:rotate(360deg)}}
@media (prefers-reduced-motion:reduce){.ap-btn__busy{animation:none;border-right-color:currentColor;opacity:.6}}
.ap-btn.is-busy{cursor:progress}
.ap-tab__icon{flex:none;margin-right:6px;color:$mute}
.ap-btn__why{position:absolute;width:1px;height:1px;overflow:hidden;clip:rect(0 0 0 0);clip-path:inset(50%);white-space:nowrap}

.ap-seg{display:inline-flex;padding:2px;border-radius:$rmd;background:$raised}
.ap-seg button{height:$ctlsm;padding:0 12px;border:0;border-radius:$rsm;background:transparent;color:$mute;font:inherit;cursor:pointer}
.ap-seg--fill{display:flex}
.ap-seg--fill button{flex:1;padding:0 8px}
.ap-seg button[aria-checked=true]{background:$chip;color:$text;font-weight:600}
.ap-seg button:disabled{color:$line;cursor:default}

.ap-switch,.ap-check{display:inline-flex;align-items:center;gap:10px;padding:0;border:0;border-radius:$rsm;background:transparent;color:$text;font:inherit;text-align:left;cursor:pointer}
.ap-switch__track{display:inline-flex;width:34px;height:20px;padding:2px;border-radius:10px;background:$mute;box-sizing:border-box}
.ap-switch__knob{width:16px;height:16px;border-radius:8px;background:$panel}
.ap-switch[aria-checked=true] .ap-switch__track{background:$accent;justify-content:flex-end}
.ap-switch[aria-checked=true] .ap-switch__knob{background:$on}
.ap-check__box{display:inline-flex;align-items:center;justify-content:center;width:16px;height:16px;border-radius:4px;box-shadow:inset 0 0 0 1.5px $mute;box-sizing:border-box}
.ap-check[aria-checked=true] .ap-check__box,.ap-check[aria-checked=mixed] .ap-check__box{background:$accent;color:$on;box-shadow:none}
.ap-check__dash{width:8px;height:2px;border-radius:1px;background:currentColor}
.ap-switch:disabled,.ap-check:disabled{color:$mute;cursor:default}

.ap-slider{display:inline-flex;align-items:center;gap:8px;color:$mute}
.ap-slider input{width:96px;height:4px;margin:0;accent-color:$accent}
.ap-slider--fill{display:flex;flex:1 1 auto;min-width:0}
.ap-slider--fill input{flex:1;width:auto;min-width:0}
.ap-slider input:disabled{accent-color:$line;cursor:default}

.ap-player{display:flex;align-items:center;gap:$sthree;box-sizing:border-box;width:100%;padding:$sone $stwo;border-radius:$rmd;background:$raised}
.ap-player--floating{background:$panel;box-shadow:$sfloat}
.ap-player__place{display:flex;flex:1;min-width:0}
.ap-player__time{flex:none;font-family:$mono;font-size:12px;font-variant-numeric:tabular-nums}

.ap-picker{display:inline-flex;align-items:center;gap:8px;min-width:0;max-width:100%;box-sizing:border-box;height:$ctl;padding:0 10px;border:0;border-radius:$rsm;background:$raised;color:$text;font:inherit;white-space:nowrap;cursor:pointer}
.ap-picker--fill{display:flex;width:100%;box-sizing:border-box}
.ap-picker--fill .ap-picker__value{flex:1;text-align:left}
.ap-picker--lg{height:40px;padding:0 12px;border-radius:$rmd}
.ap-picker__label{flex:none;color:$mute}
.ap-picker .ap-icon{color:$mute}
.ap-picker:disabled{color:$mute;cursor:default}
.ap-picker:disabled .ap-icon{color:$line}
.ap-picker__value{min-width:0;overflow:hidden;text-overflow:ellipsis}
.ap-picker__value.is-empty{color:$mute}

.ap-field,.ap-field__main{display:flex;flex-direction:column;gap:4px}
.ap-field__label{color:$mute}
.ap-field__well{display:flex;align-items:center;gap:8px;height:$ctl;padding:0 10px;border-radius:$rsm;background:$raised;color:$mute;overflow:hidden}
.ap-field__well .ap-chip{flex:none}
.ap-field__well--search{border-radius:$rmd}
.ap-field__well--lg{height:40px;padding:0 12px}
.ap-field__well--multi{align-items:flex-start;height:auto;min-height:72px;padding:8px 10px}
.ap-field__well--multi .ap-field__input{min-height:56px;resize:none;line-height:20px}
.ap-field__well--rows{min-height:0}
.ap-field__well--rows .ap-field__input{min-height:calc(var(--ap-rows) * 20px)}
.ap-field__well--panel{background:$panel}
.ap-field__well:focus-within,.ap-field__well.is-focus{box-shadow:inset 0 0 0 2px $accent}
.ap-field__well.is-error{box-shadow:inset 0 0 0 2px $danger}
.ap-field__input{flex:1;min-width:0;height:100%;padding:0;border:0;outline:0;background:transparent;color:$text;font:inherit}
.ap-field__input::placeholder{color:$mute}
.ap-field__input--numeric{font-variant-numeric:tabular-nums}
.ap-field__input:disabled{color:$mute;cursor:default}
.ap-field__input:disabled::placeholder{color:$line}
.ap-field__error{color:$danger}
.ap-field__hint{color:$mute}
.ap-field--float{position:relative}
.ap-field--float>.ap-field__error,.ap-field--float>.ap-field__hint{position:absolute;top:100%;left:0;z-index:$lfloat;margin-top:4px;padding:4px 8px;border-radius:$rsm;background:$panel;box-shadow:0 0 0 1px $line;white-space:nowrap}

.ap-chip{display:inline-flex;align-items:center;gap:6px;height:24px;padding:0 8px;border-radius:$rsm;background:$chip;color:$text;box-sizing:border-box;white-space:nowrap}
.ap-chip--suggested{background:transparent;border:1px dashed $mute}
.ap-chip--filter{background:$accent;color:$on;font-weight:500}
.ap-chip--excluded{color:$mute;text-decoration:line-through}
.ap-chip.is-muted{color:$mute}
.ap-chip__conf{font-family:$mono;font-size:11px;color:$mute}
.ap-chip__act{display:inline-flex;color:$mute}
.ap-chip__press:hover .ap-chip__act,.ap-chip__press:focus-visible .ap-chip__act{color:$text}
.ap-chip__x{display:inline-flex;align-items:center;justify-content:center;width:16px;height:16px;margin-right:-4px;padding:0;border:0;border-radius:4px;background:transparent;color:inherit;cursor:pointer}
.ap-chip__press{display:inline-flex;align-items:center;gap:6px;align-self:stretch;margin-left:-8px;padding:0 0 0 8px;border:0;border-radius:$rsm;background:transparent;color:inherit;font:inherit;white-space:nowrap;cursor:pointer}
.ap-chip__press:last-child{margin-right:-8px;padding-right:8px}
.ap-chip.is-pressable:hover{background:$raised}
.ap-chip__kind{color:$mute;font-size:12px}
.ap-chip__warn{display:inline-flex;margin-left:-2px;color:$warn}
.ap-chip__menu{display:inline-flex;align-items:center;justify-content:center;width:16px;height:16px;margin-right:-4px;padding:0;border:0;border-radius:4px;background:transparent;color:$mute;cursor:pointer}
.ap-chip__menu:hover,.ap-chip__menu[aria-expanded=true]{background:$raised;color:$text}
.ap-chip__menu+.ap-chip__x{margin-left:-4px}

.ap-rel{display:flex;flex-direction:column;gap:2px;min-width:0}
.ap-rel__title{padding:0 0 2px;font-size:12px;line-height:16px;font-weight:600;color:$mute}
.ap-rel__list{display:flex;flex-direction:column;margin:0;padding:0;list-style:none}
.ap-rel__row{display:flex;align-items:center;gap:8px;width:100%;height:28px;padding:0 8px;border:0;border-radius:$rsm;background:transparent;color:$text;font:inherit;text-align:left;cursor:pointer}
.ap-rel__row:hover{background:$raised}
.ap-rel__row.is-static{cursor:default}
.ap-rel__row.is-static:hover{background:transparent}
.ap-rel__name{flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ap-rel__detail{color:$mute;white-space:nowrap}
.ap-rel__count{font-family:$mono;font-size:12px;color:$mute}
.ap-rel__empty{padding:4px 8px;color:$mute}
.ap-rel>.ap-btn{align-self:flex-start}
.ap-rel__item{display:flex;align-items:center;gap:$stwo;border-radius:$rsm}
.ap-rel__item>.ap-rel__row{flex:1;min-width:0;width:auto}
.ap-rel__item--action{padding-right:$sone}
.ap-rel__item--action:hover,.ap-rel__item.is-active,.ap-rel__item.is-active>.ap-rel__row{background:$raised}
.ap-rel__row--picture{height:auto;padding:$sone}
.ap-rel__text{flex:1;min-width:0;display:flex;flex-direction:column}
.ap-rel__text .ap-rel__name{flex:none;font-weight:500}
.ap-rel__text .ap-rel__detail{font-size:12px;line-height:16px;overflow:hidden;text-overflow:ellipsis}

.ap-badge{font-family:$mono;font-size:12px;color:$mute}
.ap-badge--alert{padding:1px 6px;border-radius:$pill;background:$accent;color:$on;font-size:11px}
.ap-badge--key{flex:none;padding:1px 6px;border-radius:4px;background:$chip;color:$text;font-size:11px;font-weight:500;white-space:nowrap}
.ap-badge--key.is-marked{box-shadow:0 0 0 $strong $accent}
.ap-badge--key .ap-mark{background:transparent;color:inherit}

.ap-status{display:inline-flex;align-items:center;gap:6px;overflow-wrap:break-word}
.ap-status i{width:8px;height:8px;border-radius:4px;background:$mute}
.ap-status--ok i{background:$ok}
.ap-status--warn i{background:$warn}
.ap-status--danger i{background:$danger}
.ap-status--idle{color:$mute}

.ap-pill{display:inline-flex;align-items:center;gap:8px;height:30px;padding:0 4px 0 12px;border-radius:15px;background:$panel;color:$text;box-sizing:border-box;white-space:nowrap}
.ap-pill:not(:has(.ap-pill__action)){padding-right:12px}
.ap-pill--raised{background:$raised}
.ap-pill::before{content:"";width:8px;height:8px;border-radius:4px;background:$mute}
.ap-pill:has(.ap-icon)::before{display:none}
.ap-pill--ok::before{background:$ok}
.ap-pill--warn::before{background:$warn}
.ap-pill--danger::before{background:$danger}
.ap-pill--warn .ap-icon{color:$warn}
.ap-pill--danger .ap-icon{color:$danger}
.ap-pill--idle{color:$mute}
.ap-pill__open{padding:0;border:0;border-radius:4px;background:transparent;color:inherit;font:inherit;cursor:pointer}
.ap-pill__open:hover{text-decoration:underline;text-underline-offset:3px}
.ap-pill__action{display:inline-flex}
.ap-pill:has(.ap-pill__menu){padding-right:4px}
.ap-pill__menu .ap-btn{height:22px;border-radius:11px;font-weight:500}

.ap-crumbs{display:flex;align-items:center;gap:2px;height:$ctl;padding:0 4px;border-radius:$rmd;background:$raised;color:$mute;box-sizing:border-box;min-width:0;overflow:hidden}
.ap-crumb{height:24px;padding:0 8px;border:0;border-radius:$rsm;background:transparent;color:$mute;font:inherit;white-space:nowrap;cursor:pointer}
.ap-crumb:hover{background:$chip}
.ap-crumb.is-current{color:$text;font-weight:600}
.ap-crumbs__badge{margin-left:auto;margin-right:4px;padding:1px 8px;border-radius:$pill;background:$chip;color:$text;font-size:11px;font-weight:500;white-space:nowrap}

.ap-tabs{display:flex;flex-wrap:wrap;align-items:center;gap:4px}
.ap-tabs__list{position:absolute;width:0;height:0}
.ap-tab{display:flex;align-items:center;justify-content:center;gap:6px;height:34px;padding:0 8px 0 12px;border-radius:$rmd $rmd 0 0;color:$mute}
.ap-tab:hover,.ap-tab.is-hover{color:$text}
.ap-tab.is-active{background:$panel;color:$text;font-weight:500}
.ap-tab__label{height:100%;padding:0;border:0;border-radius:4px;background:transparent;color:inherit;font:inherit;cursor:pointer}
.ap-tab__x,.ap-tabs__new{display:inline-flex;align-items:center;justify-content:center;padding:0;border:0;border-radius:4px;background:transparent;color:$mute;cursor:pointer}
.ap-tab__x{width:18px;height:18px;visibility:hidden}
.ap-tab.is-active .ap-tab__x,.ap-tab:hover .ap-tab__x,.ap-tab.is-hover .ap-tab__x,.ap-tab:focus-within .ap-tab__x,.ap-tab.is-focus .ap-tab__x{visibility:visible}
.ap-tab__x:hover{background:$chip;color:$text}
.ap-tabs__new{width:32px;height:32px;border-radius:$rsm}
.ap-tab.is-pinned{padding:0 12px}
.ap-tab__label .ap-tab__pin{display:inline-block;margin-right:6px;vertical-align:-2px}

.ap-row{display:flex;align-items:center;gap:8px;width:100%;height:$rowh;padding:0 10px;border:0;border-radius:$rsm;background:transparent;color:$text;font:inherit;text-align:left;cursor:pointer}
.ap-row:hover,.ap-row.is-hover{background:$raised}
.ap-row.is-current{background:$chip;box-shadow:inset 3px 0 0 $accent;font-weight:600}
.ap-row.is-current:focus-visible{box-shadow:inset 3px 0 0 $accent,$ring}
.ap-row.is-muted{color:$mute}
.ap-row__note{min-width:0;flex-shrink:1;color:$mute;font-weight:400;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.ap-row__label{flex:1 1 auto;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ap-row__count{font-family:$mono;font-size:12px;font-weight:400;color:$mute}
.ap-row--cool .ap-icon{color:$cool}
.ap-row--warm .ap-icon{color:$warm}
.ap-row.is-muted .ap-icon{color:$mute}
.ap-row--two{align-items:flex-start;height:auto;min-height:$rowh;padding-top:6px;padding-bottom:6px}
.ap-row--two>.ap-icon{margin-top:2px}
.ap-row__text{display:flex;flex:1 1 auto;flex-direction:column;min-width:0}
.ap-row__detail{color:$mute;font-size:12px;font-weight:400;line-height:16px;overflow-wrap:anywhere}

.ap-menu{display:inline-flex;flex-direction:column;min-width:240px;padding:4px;border-radius:$rmd;background:$panel;box-shadow:$sfloat}
.ap-menu button{display:flex;align-items:center;justify-content:space-between;gap:24px;height:30px;padding:0 10px;border:0;border-radius:$rsm;background:transparent;color:$text;font:inherit;text-align:left;cursor:pointer}
.ap-menu button:hover,.ap-menu button.is-active{background:$chip}
.ap-menu button>span{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ap-menu button.ap-menu__pictured{justify-content:flex-start;gap:8px}
.ap-menu button.ap-menu__pictured>span:not(.ap-cutout){flex:1 1 auto}
.ap-menu kbd{flex:none;white-space:nowrap;font-family:$mono;font-size:11px;font-weight:500;color:$mute}
.ap-menu .ap-menu__reason{flex:none;white-space:nowrap;color:$mute}
.ap-menu button.is-danger,.ap-menu button.is-danger kbd{color:$danger}
.ap-menu button:disabled,.ap-menu button:disabled kbd{background:transparent;color:$mute;opacity:.55;cursor:default}
.ap-menu hr{width:auto;height:1px;margin:4px 6px;border:0;background:$line}
.ap-menu button>.ap-icon{color:$mute}
.ap-menu button[aria-expanded=true]{background:$chip}
.ap-menu__parent{position:relative;display:flex;flex-direction:column}
.ap-menu--sub{position:absolute;top:-4px;left:calc(100% + 4px);z-index:$lraised}
.ap-menu--sub.is-flipped{left:auto;right:calc(100% + 4px)}

.ap-tile{display:flex;flex-direction:column;gap:var(--tile-gap, 6px);min-width:0}
.ap-tile__img{position:relative;display:flex;align-items:center;justify-content:center;border-radius:$rsm;background:$cool;color:$mute;overflow:hidden}
.ap-tile__img img{position:absolute;inset:0;width:100%;height:100%;object-fit:cover}
.ap-tile__img>img:not(.ap-tile__icon){opacity:0;transition:opacity $mquick}
.ap-tile__img>img[data-loaded]{opacity:1}
.ap-tile--hover .ap-tile__img,.ap-tile--default:hover .ap-tile__img{box-shadow:0 0 0 2px $line}
.ap-tile--selected .ap-tile__img{box-shadow:0 0 0 3px $accent}
.ap-tile--focus .ap-tile__img{box-shadow:$ring}
.ap-tile--loading .ap-tile__img{background:$raised}
.ap-tile--error .ap-tile__img{background:$raised;box-shadow:inset 0 0 0 1px $line}
.ap-tile--cut .ap-tile__img{opacity:$cut}
.ap-tile--turn .ap-tile__img>img:not(.ap-tile__icon){transform:rotate(var(--tile-turn))}
.ap-tile--side .ap-tile__img{container-type:size}
.ap-tile--side .ap-tile__img>img:not(.ap-tile__icon){inset:auto;top:50%;left:50%;width:100cqh;height:100cqw;transform:translate(-50%, -50%) rotate(var(--tile-turn))}
.ap-tile--gone .ap-tile__img{filter:grayscale(1)}
.ap-tile--gone .ap-tile__img::before{content:"";position:absolute;inset:0;z-index:$lraised;border:1px dashed $mute;border-radius:inherit;pointer-events:none}
.ap-tile--suggested .ap-tile__img::before{content:"";position:absolute;inset:0;z-index:$lraised;border:1px dashed $mute;border-radius:inherit;pointer-events:none}
.ap-tile--gone .ap-tile__img::after{content:"";position:absolute;inset:0;background:$panel;opacity:.6;pointer-events:none}
.ap-tile__gone{position:absolute;left:6px;top:6px;z-index:$lraised;max-width:calc(100% - 12px);box-sizing:border-box;padding:1px 6px;border-radius:4px;background:$panel;color:$text;font-size:12px;line-height:16px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ap-tile--gone .ap-tile__name,.ap-tile--gone .ap-tile__label{color:$mute}
.ap-tile__corner{position:absolute;right:6px;bottom:6px;display:flex;gap:4px;opacity:0}
.ap-tile--hover .ap-tile__corner,.ap-tile--focus .ap-tile__corner,.ap-tile:hover .ap-tile__corner,.ap-tile:focus-within .ap-tile__corner,.ap-tile__corner.is-shown{opacity:1}
.ap-tile__action{display:flex;opacity:0}
.ap-tile--hover .ap-tile__action,.ap-tile--focus .ap-tile__action,.ap-tile:hover .ap-tile__action,.ap-tile:focus-within .ap-tile__action{opacity:1}
.ap-tile__corner .ap-btn,.ap-tile__corner .ap-btn[aria-pressed=true],.ap-tile__corner .ap-btn--plain:hover{background:$panel;color:$text;box-shadow:0 0 0 1px $line}
.ap-tile__corner .ap-btn:focus-visible{box-shadow:$ring}
.ap-tile__foot{position:absolute;left:6px;right:6px;bottom:6px;display:flex;align-items:flex-end;gap:$sone}
.ap-tile__tags{position:relative;display:flex;flex:1;flex-wrap:wrap;gap:$sone;min-width:0;max-height:$ctlxs;margin-right:calc(2 * $ctlxs + $stwo);overflow:hidden}
.ap-tile__tags .ap-chip{max-width:100%;background:$panel}
.ap-tile__badge{flex:none;padding:1px 6px;border-radius:4px;background:$panel;color:$text;font-family:$mono;font-size:11px}
.ap-tile__label{color:$mute;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;line-height:var(--name-leading, 20px)}
.ap-tile--stack{isolation:isolate}
.ap-tile--stack .ap-tile__img{overflow:visible}
.ap-tile--stack .ap-tile__img>img:not(.ap-tile__icon){border-radius:inherit}
.ap-tile--stack .ap-tile__img::after{content:"";position:absolute;inset:0;z-index:-1;border-radius:inherit;pointer-events:none;box-shadow:3px -3px 0 -1px $panel,3px -3px 0 0 $line,6px -6px 0 -1px $panel,6px -6px 0 0 $line}
.ap-tile__tick{position:absolute;top:$stwo;left:$stwo;display:flex}
.ap-tile__stack{position:absolute;left:6px;top:6px;z-index:$lraised;display:flex}
.ap-tile__stack .ap-btn{background:$panel;color:$text;box-shadow:0 0 0 1px $line;font-family:$mono}
.ap-tile__stack .ap-btn:focus-visible{box-shadow:$ring}

.ap-mark{padding:0;border-radius:2px;background:$mark;color:$text}

.ap-tile--kind .ap-tile__img{background:$raised;color:$mute}
.ap-tile--kind .ap-tile__img{flex-direction:column;gap:6px}
.ap-tile__img img.ap-tile__icon{position:static;inset:auto;flex:none;width:clamp(16px, 40%, 96px);height:auto;aspect-ratio:1 / 1;object-fit:contain}
.ap-tile__name{overflow:hidden;text-overflow:ellipsis;white-space:nowrap;line-height:var(--name-leading, 20px)}

.ap-folder{display:flex;align-items:center;gap:10px;width:100%;height:56px;padding:0 12px;border:0;border-radius:$rmd;background:$raised;color:$mute;font:inherit;text-align:left;box-sizing:border-box;cursor:pointer}
.ap-folder.is-cut{opacity:$cut}
.ap-folder>svg{flex:none}
.ap-folder:hover{background:$chip}
.ap-folder.is-selected{box-shadow:0 0 0 2px $accent}
.ap-folder__text{display:flex;flex-direction:column;min-width:0;line-height:18px}
.ap-folder__name{color:$text;font-weight:500;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ap-folder__count{font-size:11px}

.ap-lrow{display:grid;gap:12px;align-items:center;height:$rowh;padding:0 10px;border-radius:$rsm;color:$text}
.ap-lrow span{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;color:$mute}
.ap-lrow span:first-child{color:inherit}
.ap-lrow.is-header{border-bottom:1px solid $line;border-radius:0;color:$mute}
.ap-lrow.is-selected{background:$chip;box-shadow:inset 3px 0 0 $accent}
.ap-lrow.is-selected span:first-child{font-weight:600}
.ap-lrow.is-muted{color:$mute}
.ap-lrow span:has(>.ap-lrow__sort){overflow:visible}
.ap-lrow__sort{appearance:none;max-width:100%;margin:0 -6px;padding:2px 6px;border:0;border-radius:$rsm;background:none;color:inherit;font:inherit;text-align:inherit;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;cursor:pointer}
.ap-lrow__sort:hover{background:$chip;color:$text}
.ap-lrow [aria-sort] .ap-lrow__sort{color:$text;font-weight:600}

.ap-progress{display:flex;flex-direction:column;gap:6px}
.ap-progress__track{height:6px;border-radius:3px;background:$chip;overflow:hidden}
.ap-progress__track i{display:block;height:100%;border-radius:3px;background:$accent}
.ap-progress__label{color:$mute}
.ap-progress--warn .ap-progress__track i{background:$warn}
.ap-progress--warn .ap-progress__label{color:$warn}
.ap-progress--going .ap-progress__track i{width:30%;animation:ap-going 1.6s ease-in-out infinite}
@keyframes ap-going{from{transform:translateX(-100%)}to{transform:translateX(340%)}}
@media (prefers-reduced-motion:reduce){.ap-progress--going .ap-progress__track i{width:100%;animation:none;opacity:.35}}
.ap-prose{display:flex;flex-direction:column;gap:$stwo;margin:0;color:$text;font-size:13px;line-height:20px;overflow-wrap:anywhere;white-space:pre-line}
.ap-prose--reading{font-size:15px;line-height:24px}
.ap-prose--muted{color:$mute}
.ap-prose p,.ap-prose ul,.ap-prose ol{margin:0}
.ap-prose ul,.ap-prose ol{padding-left:24px;white-space:normal}
.ap-prose code{padding:0 $sone;border-radius:$rsm;background:$raised;font-family:$mono;font-size:12px}
.ap-prose a{color:inherit;text-decoration:underline}

.ap-banner{display:flex;flex-wrap:wrap;align-items:center;gap:10px;padding:10px 12px;border-radius:$rmd;background:$raised;color:$text}
.ap-banner__text{flex:1 1 180px}
.ap-banner--warn{box-shadow:inset 3px 0 0 $warn}
.ap-banner--danger{box-shadow:inset 3px 0 0 $danger}
.ap-banner__close{margin:-4px -4px -4px 0}

.ap-selbar{display:flex;align-items:center;gap:12px;height:44px;padding:0 8px 0 14px;border-radius:$rlg;background:$accent;color:$on;box-sizing:border-box}
.ap-selbar__summary{font-weight:600;white-space:nowrap}
.ap-selbar .ap-mono{opacity:.75}
.ap-selbar__actions{display:flex;align-items:center;gap:6px;margin-left:auto;min-width:0}
.ap-selbar__actions > *{flex:none}
.ap-selbar__actions > [data-over]{display:none}
.ap-selbar__more{display:inline-flex}
.ap-selbar__more--idle{position:absolute;visibility:hidden;pointer-events:none}
.ap-selbar .ap-btn{height:$ctlsm;padding:0 10px;background:transparent;color:$on;box-shadow:inset 0 0 0 1px $on}
.ap-selbar .ap-btn--primary{background:$on;color:$accent;box-shadow:none}

.ap-toast{display:inline-flex;align-items:center;gap:12px;padding:10px 12px;border-radius:$rmd;background:$accent;color:$on;box-shadow:$stoast}
.ap-toast__action{display:inline-flex;align-items:center;gap:6px;height:24px;padding:0 8px;border:0;border-radius:$rsm;background:$on;color:$accent;font:inherit;font-weight:600;cursor:pointer}

.ap-dialog{display:flex;flex-direction:column;gap:12px;max-width:440px;padding:20px;border-radius:$rlg;background:$panel;color:$text;box-shadow:$sdialog;box-sizing:border-box}
.ap-dialog__title{font-size:15px;line-height:22px;font-weight:600}
.ap-dialog__body{color:$mute}
.ap-dialog__body p{margin:0 0 $stwo}
.ap-dialog__body p:last-child{margin-bottom:0}
.ap-dialog__actions{display:flex;justify-content:flex-end;gap:8px}

.ap-empty{display:flex;flex-direction:column;align-items:center;gap:8px;padding:24px;border-radius:$rmd;background:$raised;color:$text;text-align:center}
.ap-empty--plain{background:transparent}
.ap-empty .ap-icon{color:$mute}
.ap-empty__title{font-size:15px;line-height:22px;font-weight:600}
.ap-empty__body{color:$mute}

.ap-disclosure{display:flex;flex-direction:column;gap:12px;min-width:0}
.ap-disclosure__head{display:flex;flex-wrap:wrap;align-items:center;gap:0 8px;min-width:0;min-height:$ctlsm}
.ap-disclosure__toggle{display:inline-flex;align-items:center;gap:6px;min-width:0;min-height:$ctlsm;margin:0 auto 0 -6px;padding:0 8px 0 6px;border:0;border-radius:$rsm;background:transparent;color:$text;font:inherit;text-align:left;cursor:pointer}
.ap-disclosure__toggle:hover{background:$raised}
.ap-disclosure__toggle .ap-icon{color:$mute}
.ap-disclosure__title{font-size:15px;line-height:22px;font-weight:600;overflow-wrap:anywhere}
.ap-disclosure__end{display:flex;align-items:center;gap:8px;min-width:0;max-width:100%}
.ap-disclosure__summary{min-width:0;color:$mute;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ap-disclosure__body{display:flex;flex-direction:column;gap:12px;min-width:0}
.ap-disclosure--l3{gap:2px}
.ap-disclosure--l3 + .ap-disclosure--l3{margin-top:16px}
.ap-disclosure--l3 > .ap-disclosure__body{gap:1px;padding-left:12px}
.ap-disclosure--l3 > .ap-disclosure__body > .ap-heading--l3:not(:first-child){margin-top:8px}


.ap-heading{display:flex;flex-direction:column;gap:2px;min-width:0}
.ap-heading__line{display:flex;flex-wrap:wrap;align-items:baseline;gap:2px 12px;min-width:0}
.ap-heading__title{margin:0;min-width:0;font-size:15px;line-height:22px;font-weight:600;overflow-wrap:anywhere}
.ap-heading__meta{min-width:0;color:$mute;overflow-wrap:anywhere}
.ap-heading__count{color:$mute;font-family:$mono;font-size:12px;line-height:16px;white-space:nowrap}
.ap-heading__body{margin:0;color:$mute}

.ap-seclabel{display:flex;align-items:center;min-width:0;color:$mute}
.ap-seclabel__title{margin:0;min-width:0;padding:4px 8px;font-size:11px;line-height:16px;font-weight:600;letter-spacing:.06em;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ap-seclabel--fold .ap-seclabel__title{padding-left:0}

.ap-props{display:flex;flex-direction:column;gap:8px;min-width:0;margin:0}
.ap-props__row{display:flex;gap:12px;min-width:0}
.ap-props dt{flex:0 0 96px;color:$mute}
.ap-props dd{display:flex;flex-direction:column;align-items:flex-start;gap:2px;min-width:0;margin:0;overflow-wrap:anywhere}
.ap-props__value{max-width:100%;user-select:text}
.ap-props__value.is-clamped{display:-webkit-box;-webkit-box-orient:vertical;overflow:hidden}
.ap-props dd>.ap-btn{margin-left:-8px;font-family:inherit}

.ap-download{display:flex;flex-direction:column;gap:8px;min-width:0;padding:10px 12px;border-radius:$rmd;background:$raised}
.ap-download__line{display:flex;flex-wrap:wrap;align-items:center;gap:4px 12px;min-width:0}
.ap-download__name{min-width:0;font-weight:600;overflow-wrap:anywhere}
.ap-download__mark{padding:0 6px;border-radius:$rsm;box-shadow:inset 0 0 0 1px $line;color:$text;font-size:12px;line-height:18px;white-space:nowrap}
.ap-download__detail{min-width:0;color:$mute;font-family:$mono;font-size:12px;line-height:16px}
.ap-download__actions{display:flex;flex-wrap:wrap;gap:8px;margin-left:auto}
.ap-download__body{color:$mute;overflow-wrap:anywhere}
.ap-download--failed .ap-download__body{color:$danger}
.ap-download--panel{background:$panel}

.ap-licence{display:flex;flex-direction:column;gap:4px;min-width:0;padding:10px 12px;border-radius:$rmd;background:$raised}
.ap-licence--plain{padding:0;background:transparent}
.ap-licence__line{display:flex;flex-wrap:wrap;align-items:center;gap:4px 12px;min-width:0}
.ap-licence__name{min-width:0;font-weight:600;overflow-wrap:anywhere}
.ap-licence__id{padding:0 6px;border-radius:$rsm;background:$chip;font-family:$mono;font-size:12px;line-height:20px;white-space:nowrap}
.ap-licence__summary{margin:0;color:$mute}
.ap-licence__source{color:$mute;font-family:$mono;font-size:12px;line-height:16px;overflow-wrap:anywhere}
.ap-licence__links{display:flex;flex-wrap:wrap;gap:4px;margin-left:-8px}
.ap-licence__text{max-height:200px;margin:4px 0 0;padding:10px 12px;overflow:auto;border-radius:$rsm;background:$panel;color:$text;font-family:$mono;font-size:12px;line-height:18px;white-space:pre-wrap;overflow-wrap:anywhere}
.ap-licence__text:focus-visible{outline:0;box-shadow:$ring}

.ap-iconpick{display:inline-flex;flex-direction:column;gap:10px;padding:10px;border-radius:$rmd;background:$panel;box-shadow:$sfloat}
.ap-iconpick__grid{display:grid;grid-template-columns:repeat(6, $ctl);gap:4px}
.ap-iconpick__grid button{display:flex;align-items:center;justify-content:center;width:$ctl;height:$ctl;padding:0;border:0;border-radius:$rsm;background:transparent;color:$text;cursor:pointer}
.ap-iconpick__grid button:hover{background:$raised}
.ap-iconpick__grid button[aria-pressed=true]{background:$chip;box-shadow:inset 0 0 0 2px $accent}
.ap-iconpick--cool .ap-iconpick__grid .ap-icon{color:$cool}
.ap-iconpick--warm .ap-iconpick__grid .ap-icon{color:$warm}
.ap-iconpick__tints{display:flex;align-items:center;gap:8px;padding-top:10px;border-top:1px solid $line}
.ap-iconpick__tints button{width:24px;height:24px;padding:0;border:0;border-radius:$rsm;cursor:pointer}
.ap-iconpick__tints button[aria-pressed=true]{box-shadow:$ring}
.ap-iconpick__tint--ink{background:$text}
.ap-iconpick__tint--cool{background:$cool}
.ap-iconpick__tint--warm{background:$warm}

/* Round A (item 15): one heading with levels, one fold, one status, Popover, MenuButton, one toast host, MediumBadge, SourceChip. */
.ap-heading__fold:focus-visible,.ap-heading--button:focus-visible,.ap-toast__close:focus-visible,.ap-toast__action:focus-visible,.ap-source.is-pressable:focus-visible{outline:0;box-shadow:$ring}
.ap-heading--l1 .ap-heading__title{font-size:20px;line-height:28px}
.ap-heading--l3 .ap-heading__line,.ap-heading--l4 .ap-heading__line,.ap-heading--fold .ap-heading__line{align-items:center}
.ap-heading--l3 .ap-heading__title{padding:4px 8px;font-size:12px;line-height:16px;color:$mute;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ap-heading--l3.ap-heading--fold .ap-heading__title{padding:0}
.ap-heading--l4{width:100%;padding:10px 2px 4px;border:0;border-bottom:1px solid $line;border-radius:0;background:transparent;color:$text;font:inherit;text-align:left;box-sizing:border-box}
.ap-heading--l4 .ap-heading__line{gap:8px}
.ap-heading--l4 .ap-heading__title{font-size:13px;line-height:20px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ap-heading--sticky{position:sticky;top:0;z-index:$lraised;background:$panel}
.ap-heading--button{border-radius:$rsm $rsm 0 0;cursor:pointer}
.ap-heading--button:hover{background:$raised}
.ap-heading__fold{display:inline-flex;align-items:center;gap:6px;min-width:0;min-height:$ctlsm;margin:0 0 0 -6px;padding:0 8px 0 6px;border:0;border-radius:$rsm;background:transparent;color:inherit;font:inherit;font-weight:inherit;text-align:left;cursor:pointer}
.ap-heading__fold:hover{background:$raised}
.ap-heading__fold .ap-icon{color:$mute}
.ap-heading--l3 .ap-heading__fold{min-height:24px;margin:0;padding:4px 8px 4px 4px}
.ap-heading--l3 .ap-heading__line{flex-wrap:nowrap}
.ap-heading--l3 .ap-heading__fold{max-width:100%;box-sizing:border-box}
.ap-heading--l3 .ap-heading__fold>span{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ap-heading__end{display:flex;flex-wrap:wrap;align-items:center;gap:$stwo;min-width:0;margin-left:auto}
.ap-heading__note,.ap-heading__summary{min-width:0;color:$mute;font-size:13px;font-weight:400;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}

.ap-status__detail{color:$mute}
.ap-status--icon .ap-icon{color:$mute}
.ap-status--ok .ap-icon{color:$ok}
.ap-status--warn .ap-icon{color:$warn}
.ap-status--danger .ap-icon{color:$danger}
.ap-status>.ap-btn{margin-left:2px}

.ap-medium{display:inline-flex;align-items:center;gap:4px;height:18px;padding:0 6px;border-radius:4px;background:$chip;color:$text;font-size:11px;line-height:16px;font-weight:500;white-space:nowrap;box-sizing:border-box}
.ap-medium--suggested{border:1px dashed $mute;background:$panel;color:$mute;font-weight:400}
.ap-medium__conf{font-family:$mono;font-size:10px;color:$mute}
.ap-tile__medium{position:absolute;top:6px;right:6px;display:flex}
.ap-tile__medium .ap-medium{background:$panel}

.ap-source{display:inline-flex;align-items:center;gap:4px;max-width:100%;height:20px;padding:0 6px;border:0;border-radius:4px;background:$raised;color:$mute;font:inherit;font-size:12px;line-height:16px;white-space:nowrap;box-sizing:border-box}
.ap-source .ap-icon{flex:none}
.ap-source__label{color:$text}
.ap-source__detail{min-width:0;overflow:hidden;text-overflow:ellipsis}
.ap-source__score{font-family:$mono;font-size:11px}
.ap-source.is-pressable{cursor:pointer}
.ap-source.is-pressable:hover{background:$chip}

.ap-swatch{display:inline-flex;align-items:center;gap:6px;min-width:0;padding:0;border:0;border-radius:$rsm;background:transparent;color:$text;font:inherit;white-space:nowrap;box-sizing:border-box}
.ap-swatch.is-pressable{margin:-2px;padding:2px;cursor:pointer}
.ap-swatch.is-pressable:hover{background:$raised}
.ap-swatch:focus-visible{outline:0;box-shadow:$ring}
.ap-swatch__colour{display:inline-flex;align-items:center;justify-content:center;flex:none;width:28px;height:28px;border-radius:$rsm;box-shadow:inset 0 0 0 1px color-mix(in srgb,currentColor 22%,transparent);box-sizing:border-box}
.ap-swatch--xs .ap-swatch__colour{width:12px;height:12px;border-radius:3px}
.ap-swatch--sm .ap-swatch__colour{width:20px;height:20px;border-radius:4px}
.ap-swatch--lg .ap-swatch__colour{width:40px;height:40px;border-radius:$rmd}
.ap-swatch__colour.is-none{box-shadow:none;border:1px dashed $mute}
.ap-swatch__text{display:inline-flex;align-items:baseline;gap:6px;min-width:0}
.ap-swatch__label{font-family:$mono;font-size:12px}
.ap-swatch__share{font-family:$mono;font-size:11px;color:$mute}
.ap-chip .ap-swatch{margin-left:-2px}

.ap-strip{display:flex;gap:1px;width:100%;height:24px;padding:1px;border-radius:$rsm;background:$line;box-sizing:border-box;overflow:hidden}
.ap-strip--sm{height:8px;border-radius:3px}
.ap-strip.is-none{padding:0;border:1px dashed $mute;background:transparent}
.ap-strip__band{flex:1 1 0;min-width:4px;height:100%;padding:0;border:0;border-radius:0}
.ap-strip__band.is-pressable{cursor:pointer}
.ap-strip__band.is-selected{box-shadow:inset 0 0 0 2px $panel,inset 0 0 0 3px $accent}
.ap-strip__band:focus-visible{outline:$ringin;outline-offset:-2px}
.ap-palette{display:flex;flex-direction:column;gap:8px;min-width:0}
.ap-palette--sm{gap:0}
.ap-palette__codes{display:flex;flex-wrap:wrap;gap:4px 16px;margin:0;padding:0;list-style:none}
.ap-palette__code{display:inline-flex}
.ap-palette__empty{color:$mute}

.ap-popover{display:inline-flex;flex-direction:column;gap:8px;min-width:240px;max-width:100%;padding:10px 12px 12px;border-radius:$rmd;background:$panel;color:$text;box-shadow:$sfloat;box-sizing:border-box}
.ap-popover__head{display:flex;align-items:center;gap:8px;min-height:24px}
.ap-popover__title{flex:1;min-width:0;font-weight:600}
.ap-popover__body{display:flex;flex-direction:column;gap:8px;min-width:0}
.ap-popover__foot{display:flex;flex-wrap:wrap;justify-content:flex-end;gap:8px;padding-top:4px}

.ap-menubutton{position:relative;display:inline-flex;min-width:0;max-width:100%}
.ap-menubutton__menu{position:absolute;top:calc(100% + 4px);left:0;z-index:$lfloat;display:flex}
.ap-menubutton--end .ap-menubutton__menu{left:auto;right:0}
.ap-menubutton .ap-btn .ap-icon:last-child:not(:first-child){color:$mute}
.ap-menu button>span{white-space:nowrap}

.ap-toast__text{flex:1;min-width:0}
.ap-toast--danger{box-shadow:inset 3px 0 0 $danger,$stoast}
.ap-toast__close{display:inline-flex;align-items:center;justify-content:center;width:20px;height:20px;margin-left:-4px;padding:0;border:0;border-radius:4px;background:transparent;color:$on;opacity:.75;cursor:pointer}
.ap-toast__close:hover{opacity:1}
.ap-toast__action+.ap-toast__action{margin-left:-6px}
.ap-toast__key{padding:0 5px;border-radius:4px;box-shadow:inset 0 0 0 1px currentColor;font-family:$mono;font-size:11px;line-height:16px;font-weight:500}
.ap-toasts{position:fixed;left:50%;bottom:24px;z-index:$ltoast;display:flex;flex-direction:column;align-items:center;gap:8px;transform:translateX(-50%);pointer-events:none}
.ap-toasts>*{pointer-events:auto}
.ap-toasts--inline{position:static;transform:none}

/* Round B (items 11, 13, 14): JobCard, one card per kind of background work; ListRow's tone for a row that must stand out. */
.ap-job{display:flex;flex-direction:column;gap:6px;min-width:0;padding:10px 12px;border-radius:$rmd;background:$raised;box-sizing:border-box}
.ap-job--paused{box-shadow:inset 3px 0 0 $warn}
.ap-job--failed{box-shadow:inset 3px 0 0 $danger}
.ap-job__line{display:flex;flex-wrap:wrap;align-items:center;gap:4px 12px;min-width:0}
.ap-job__name{min-width:0;font-weight:600;overflow-wrap:anywhere}
.ap-job__detail{min-width:0;color:$mute}
.ap-job__actions{display:flex;flex-wrap:wrap;gap:6px;margin-left:auto}
.ap-job__count{min-width:0;margin-left:auto;color:$mute;font-family:$mono;font-size:12px;line-height:16px;text-align:right;overflow-wrap:anywhere}
.ap-job__now{color:$mute;overflow-wrap:anywhere}
.ap-job__body{color:$mute;overflow-wrap:anywhere}
.ap-job--failed .ap-job__body{color:$danger}
.ap-lrow--warn{box-shadow:inset 3px 0 0 $warn}
.ap-lrow--danger{box-shadow:inset 3px 0 0 $danger}
.ap-lrow span.ap-lrow__cell--ok{color:$ok}
.ap-lrow span.ap-lrow__cell--warn{color:$warn}
.ap-lrow span.ap-lrow__cell--danger{color:$danger;font-weight:600}

/* Round 4c: Table, one sortable table over ListRows; a ListRow cell set at the end for numbers, and the sort's arrow. */
.ap-lrow span.is-end{text-align:right}
.ap-lrow__dir{display:inline-block;margin-left:4px;vertical-align:-1px}
.ap-lrow span.is-end .ap-lrow__dir{margin:0 4px 0 0}
.ap-lrow__dir.is-down{transform:rotate(180deg)}
.ap-table{display:flex;flex-direction:column;width:100%;min-width:0;box-sizing:border-box}
.ap-table--scroll{overflow:auto}
.ap-table--sticky>.ap-lrow.is-header{position:sticky;top:0;z-index:$lraised;background:$panel}
.ap-table__body{display:flex;flex-direction:column;min-width:0}
.ap-table__group{display:flex;flex-direction:column;min-width:0}
.ap-table__body>.ap-lrow,.ap-table__group>.ap-lrow{cursor:default}
.ap-table__body>.ap-lrow:not(.is-selected):hover,.ap-table__body>.ap-lrow.is-hover:not(.is-selected),.ap-table__group>.ap-lrow:not(.is-selected):hover,.ap-table__group>.ap-lrow.is-hover:not(.is-selected){background:$raised}
.ap-table__body>.ap-lrow:focus-visible,.ap-table__body>.ap-lrow.is-focus,.ap-table__group>.ap-lrow:focus-visible,.ap-table__group>.ap-lrow.is-focus{outline:$ringin;outline-offset:-2px}
.ap-table__body>.ap-empty{padding:16px}
.ap-table__loading{display:flex;flex-direction:column}
.ap-table__ghost{flex:none;height:$rowh;display:flex;align-items:center;padding:0 10px}
.ap-table__ghost::before{content:"";flex:1;height:12px;border-radius:$rsm;background:$chip}
.ap-statusbar{display:flex;align-items:center;min-width:0;height:$ctlsm;padding:0 $stwo;background:$raised;border-top:1px solid $line;color:$mute;font-size:12px;line-height:16px;white-space:nowrap;overflow:hidden;container-type:inline-size}
.ap-statusbar__start{display:flex;gap:$sfour;flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis}
.ap-statusbar__seg{display:flex;align-items:center;flex:none;height:100%;padding:0 10px;border:0;border-left:1px solid $line;border-radius:0;background:transparent;color:$text;font:inherit;cursor:default}
button.ap-statusbar__seg{cursor:pointer}
button.ap-statusbar__seg:hover,.ap-statusbar__seg.is-hover{background:$chip}
.ap-statusbar__seg:focus-visible,.ap-statusbar__seg.is-focus{outline:$ringin;outline-offset:-2px}
.ap-statusbar__seg .ap-status__detail{font-variant-numeric:tabular-nums}
.ap-statusbar__end{flex:none;padding-left:10px;border-left:1px solid $line}
@container (max-width: 720px){.ap-statusbar__seg .ap-status__detail{display:none}}
@container (max-width: 480px){.ap-statusbar__start{display:none}}
.ap-dialog--wide{max-width:none}
.ap-dialog--wide .ap-dialog__body{color:$text}

/* Round 4: Heading flush; the focus ring for custom targets; the drop target; a tool tab's states. */
.ap-heading--flush .ap-heading__title{padding:0}
.ap-ring-inset:focus-visible,.ap-ring-inset.is-focus{outline:$ringin;outline-offset:-2px}
.ap-drop.is-over{outline:2px dashed $text;outline-offset:-2px}
.ap-droptarget,.ap-disclosure.ap-drop{border-radius:$rsm}
.ap-droptarget.ap-drop--outside{border-radius:$rmd}
.ap-drop--outside.is-over{outline-offset:2px}
.ap-drop--area{display:flex;flex-direction:column;align-items:center;gap:8px;padding:16px 12px;border:2px dashed $line;border-radius:$rmd;text-align:center}
.ap-drop--area.is-over{outline:0;border-color:$text}
.ap-drop--veil{position:relative}
.ap-drop--veil.is-over{outline:0}
.ap-drop__veil{position:absolute;inset:8px;z-index:$ldrop;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:4px;border:2px dashed $text;border-radius:$rmd;background:color-mix(in srgb,$panel 80%,transparent);text-align:center;pointer-events:none}
.ap-drop__what{font-size:15px;line-height:22px;font-weight:600}
.ap-drop__how{color:$mute}
.ap-drop-line{height:2px;margin:0 8px;border-radius:1px;background:$accent}
.ap-draghint{display:inline-flex;flex-direction:column;gap:$shalf;max-width:360px;padding:6px 10px;border-radius:$rmd;background:$panel;box-shadow:$sfloat;color:$text;pointer-events:none}
.ap-draghint--at{position:fixed;z-index:$ldrag}
.ap-draghint__what{font-weight:600}
.ap-draghint__how{color:$mute}
.ap-tabstate{display:flex;flex-direction:column;align-items:center;min-width:0;padding:48px 24px}
.ap-tabstate .ap-empty{max-width:440px;padding:0}
.ap-snippet{display:flex;flex-direction:column;gap:4px;min-width:0}
.ap-snippet__label{font-size:12px;line-height:16px;font-weight:600;color:$mute}
.ap-snippet__well{display:flex;align-items:flex-start;gap:8px;padding:8px 8px 8px 12px;border-radius:$rmd;background:$raised}
.ap-snippet__text{flex:1;min-width:0;max-height:240px;margin:0;padding:2px 0;overflow:auto;font-family:$mono;font-size:12px;line-height:18px;white-space:pre-wrap;overflow-wrap:anywhere;color:$text}
.ap-snippet__copy{flex:none}
.ap-tabs--shrink{flex-wrap:nowrap;min-width:0;overflow-x:auto;scrollbar-width:none}
.ap-tabs--shrink .ap-tab{flex:0 1 auto;min-width:$tabmin;max-width:$tabmax}
.ap-tabs--shrink .ap-tab__label{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ap-tabs--shrink .ap-tabs__new{flex:none}
.ap-chip--truncate{max-width:100%}
.ap-chip--truncate .ap-chip__press{min-width:0}
.ap-chip__name{min-width:0;overflow:hidden;text-overflow:ellipsis}
.ap-check--picture .ap-check__box{background:$panel}
.ap-lrow--wrap{height:auto;min-height:$rowh;align-items:start;padding-block:$sone}
.ap-lrow--wrap span{white-space:normal;overflow-wrap:anywhere}
.ap-lrow--two{height:$rowtall;padding-block:$sone}
.ap-lrow--two.is-selected span{font-weight:inherit}
.ap-lrow span.ap-lrow__cell--two{display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:2;white-space:normal;overflow-wrap:anywhere;color:inherit}
.ap-lrow span.ap-lrow__cell--two span{white-space:normal;color:inherit}
.ap-lrow__press{padding:0;border:0;border-radius:4px;background:transparent;color:$text;font:inherit;cursor:pointer}
.ap-lrow__press:hover{text-decoration:underline}
.ap-table--virtual{flex:1;min-height:0;overflow:auto}
.ap-table--virtual .ap-lrow.is-header{position:sticky;top:0;z-index:$lraised;background:$panel}
.ap-table__body--virtual{box-sizing:border-box}
.ap-heading--l3:not(:first-child){margin-top:$shead}
.ap-heading--oneline .ap-heading__line{flex-wrap:nowrap}
.ap-heading--oneline .ap-heading__title{flex-shrink:0}
.ap-inline-error{display:flex;align-items:flex-start;gap:$stwo;margin:0;color:$danger}
.ap-inline-error .ap-icon{margin-top:2px}
.ap-inline-error__text{flex:1;min-width:0;color:$text}
.ap-keys{display:flex;flex-wrap:wrap;align-items:center;gap:$stwo $sfour;margin:0;padding:0;list-style:none;color:$mute}
.ap-keys--column{flex-direction:column;flex-wrap:nowrap;align-items:flex-start;gap:$sone}
.ap-keys__item{display:flex;align-items:center;gap:$stwo;min-width:0}
.ap-keys__keys{display:inline-flex;flex:none;gap:$sone}
.ap-keys--table{display:block;color:$text}
.ap-keys--table>.ap-keys__item{gap:$sfour;min-height:$rowh;border-bottom:$hair solid $raised}
.ap-keys--table .ap-keys__text{flex:1 1 45%;min-width:0}
.ap-keys--table .ap-keys__keys{flex:0 9999 auto;min-width:min-content;align-items:center;justify-content:flex-end;flex-wrap:wrap;padding:$shalf 0}
.ap-keys--table .ap-keys__or{color:$mute;font-size:12px}
.ap-reorder{display:flex;flex-direction:column;gap:$sone;min-width:0}
.ap-reorder__list{display:flex;flex-direction:column;gap:1px;margin:0;padding:0;list-style:none}
.ap-reorder__row{display:flex;align-items:center;gap:$sone;min-width:0;border-radius:$rsm;cursor:grab}
.ap-reorder__row:hover{background:$raised}
.ap-reorder__row.is-dragged{opacity:$cut}
.ap-reorder__row.is-fixed{cursor:default}
.ap-reorder__press{display:flex;flex:1;align-items:center;gap:$stwo;min-width:0;height:$rowh;padding:0 10px;border:0;border-radius:$rsm;background:transparent;color:$text;font:inherit;text-align:left;cursor:inherit}
.ap-reorder__press .ap-icon{color:$mute}
.ap-reorder__label{flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ap-reorder__count{color:$mute}
.ap-reorder__press .ap-badge{margin-left:auto}
.ap-reorder__hint,.ap-reorder__empty{padding:0 10px;color:$mute}
.ap-reorder__press.is-current{background:$chip;box-shadow:inset 3px 0 0 $accent;font-weight:600}
.ap-reorder__press.is-muted,.ap-reorder__press.is-muted .ap-icon{color:$mute}
.ap-reorder__press--cool .ap-icon{color:var(--thumb-cool, #6b7f93)}
.ap-reorder__press--warm .ap-icon{color:var(--thumb-warm, #8c7767)}
.ap-reorder__note{color:$mute;font-weight:400;white-space:nowrap}
.ap-reorder__end{display:flex;flex:none;align-items:center}
.ap-card{display:flex;flex-direction:column;gap:$stwo;min-width:0;padding:$sthree;border-radius:$rmd;background:$raised}
.ap-card--l2{gap:$sthree;padding:$sfour}
.ap-card__actions{display:flex;flex-wrap:wrap;align-items:center;gap:$stwo}
.ap-facts{display:grid;grid-template-columns:repeat(auto-fit, minmax($colxs, 1fr));gap:$stwo;margin:0}
.ap-fact{display:flex;flex-direction:column;gap:$shalf;min-width:0;padding:$stwo $sthree;border-radius:$rmd;background:$raised}
.ap-fact dt{font-size:12px;line-height:16px;font-weight:600;color:$mute}
.ap-fact dd{min-width:0;margin:0;overflow-wrap:anywhere}
.ap-fact__value--ok{color:$ok}
.ap-fact__value--warn{color:$warn}
.ap-fact__value--danger{color:$danger;font-weight:600}
.ap-fact__note{color:$mute}
.ap-facts--rows{display:flex;flex-direction:column;gap:0}
.ap-facts--rows .ap-fact{display:grid;grid-template-columns:minmax(0, 1fr) minmax(0, 2fr);column-gap:$ssix;row-gap:$shalf;padding:$sthree 0;border-top:1px solid $line;border-radius:0;background:none}
.ap-facts--rows .ap-fact:last-child{border-bottom:1px solid $line}
.ap-facts--rows .ap-fact dt{grid-row:1 / span 2;font-size:inherit;line-height:inherit;color:$text}
.ap-facts--rows .ap-fact dd{grid-column:2}
@media (max-width: 640px){.ap-facts--rows .ap-fact{grid-template-columns:minmax(0, 1fr)}.ap-facts--rows .ap-fact dt{grid-row:auto}.ap-facts--rows .ap-fact dd{grid-column:1}}
.ap-table--virtual .ap-table__group>.ap-heading--sticky{top:var(--row, 32px)}
.ap-article{display:flex;flex-direction:column;gap:$ssix;max-width:$mtext;min-width:0}
.ap-article__head{display:flex;flex-direction:column;gap:$stwo}
.ap-article__kicker,.ap-feature__kicker{font-size:12px;line-height:16px;font-weight:600;color:$mute}
.ap-article__title{margin:0;font-size:28px;line-height:34px;font-weight:600}
.ap-article__lead{margin:0;font-size:15px;line-height:24px;color:$mute}
.ap-article__meta{font-size:12px;line-height:16px;color:$mute}
.ap-article__body{font-size:15px;line-height:24px;overflow-wrap:anywhere}
.ap-article__body>:first-child{margin-top:0}
.ap-article__body h2{margin:32px 0 $stwo;font-size:20px;line-height:28px;font-weight:600}
.ap-article__body h3{margin:$ssix 0 $sone;font-size:15px;line-height:22px;font-weight:600}
.ap-article__body p{margin:0 0 $sthree}
.ap-article__body ul,.ap-article__body ol{margin:0 0 $sthree;padding-left:$ssix}
.ap-article__body li+li{margin-top:$sone}
.ap-article__body a{color:$text;text-decoration:underline;text-decoration-thickness:1px;text-underline-offset:3px}
.ap-article__body code{padding:1px $sone;border-radius:$rsm;background:$raised;font-family:$mono;font-size:13px}
.ap-article__body .ap-badge--key{vertical-align:1px}
.ap-article__body>.ap-callout,.ap-article__body>.ap-figure,.ap-article__body>.ap-snippet,.ap-article__body>.ap-keys,.ap-article__body>.ap-facts,.ap-article__body>.ap-props{margin:$sfour 0}
.ap-article__body>.ap-props dt{flex-basis:$colxs}
.ap-article__end{padding-top:$sfour;border-top:1px solid $line}
.ap-callout{display:flex;gap:$stwo;padding:$sthree;border-radius:$rmd;background:$raised;font-size:13px;line-height:20px}
.ap-callout>.ap-icon{margin-top:2px}
.ap-callout__text{display:flex;flex-direction:column;gap:$shalf;min-width:0}
.ap-callout__label{font-weight:600}
.ap-callout__title{font-weight:600}
.ap-callout--caution>.ap-icon,.ap-callout--caution .ap-callout__label{color:$warn}
.ap-callout__body>p{margin:0}
.ap-figure{display:flex;flex-direction:column;gap:$stwo;margin:0;min-width:0}
.ap-figure__frame{position:relative;overflow:hidden;border-radius:$rmd;background:$bg;box-shadow:0 0 0 1px $line}
.ap-figure--plain .ap-figure__frame{box-shadow:none}
.ap-figure__frame>img{display:block;width:100%;height:auto}
.ap-figure__screen{pointer-events:none}
.ap-figure__blank{width:100%;height:100%;min-height:120px}
.ap-figure__mark{position:absolute;display:inline-flex;align-items:center;justify-content:center;width:22px;height:22px;margin:-11px 0 0 -11px;border-radius:$pill;background:$accent;color:$on;box-shadow:0 0 0 2px $panel;font-family:$mono;font-size:12px;font-weight:500;z-index:$lraised}
.ap-figure__caption{font-size:13px;line-height:20px;color:$mute}
.ap-pagenav{display:grid;grid-template-columns:1fr 1fr;gap:$stwo}
.ap-pagenav__link{display:flex;align-items:center;gap:$stwo;min-width:0;padding:$stwo $sthree;border:0;border-radius:$rmd;background:$raised;color:$text;font:inherit;text-align:left;cursor:pointer}
.ap-pagenav__link:hover{background:$chip}
.ap-pagenav__link--next{flex-direction:row-reverse;text-align:right}
.ap-pagenav__words{display:flex;flex-direction:column;min-width:0}
.ap-pagenav__label{font-size:12px;line-height:16px;color:$mute}
.ap-pagenav__title{font-weight:600;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ap-wordmark{display:inline-flex;align-items:center;gap:$stwo;font-size:15px;line-height:22px;font-weight:600;white-space:nowrap}
.ap-wordmark__mark{display:inline-flex;align-items:center;justify-content:center;width:32px;height:32px;flex:none}
.ap-wordmark__mark > svg,.ap-wordmark__mark > img{display:block;width:100%;height:100%;image-rendering:pixelated}
.ap-wordmark--lg{gap:$sthree;font-size:28px;line-height:34px}
.ap-wordmark--lg .ap-wordmark__mark{width:48px;height:48px}
.ap-wordmark--xs{font-size:13px;line-height:20px}
.ap-wordmark--xs .ap-wordmark__mark{width:16px;height:16px}
.ap-site-head{display:flex;flex-direction:column;background:$panel}
.ap-site-head__bar{display:flex;align-items:center;gap:$ssix;width:100%;max-width:$smax;box-sizing:border-box;margin:0 auto;padding:$sthree $ssix}
.ap-site-head__nav{display:flex;align-items:center;gap:$sone;flex:1;min-width:0}
.ap-site-head__end{display:flex;align-items:center;gap:$stwo;margin-left:auto}
.ap-site-head__link{display:inline-flex;align-items:center;height:$ctl;padding:0 10px;border-radius:$rsm;color:$text;text-decoration:none;white-space:nowrap}
.ap-site-head__link:hover{background:$chip}
.ap-site-head__link.is-current{background:$chip;font-weight:600}
.ap-site-head--narrow .ap-site-head__bar{gap:$stwo;padding:$stwo $sthree}
.ap-site-head--narrow .ap-site-head__nav{flex-direction:column;align-items:stretch;padding:0 $sthree $sthree}
.ap-site-foot{display:flex;flex-direction:column;gap:$ssix;width:100%;max-width:$smax;box-sizing:border-box;margin:0 auto;padding:32px $ssix $ssix}
.ap-site-foot__cols{display:grid;grid-template-columns:repeat(auto-fit, minmax($colxs, 1fr));gap:$ssix}
.ap-site-foot__col{display:flex;flex-direction:column;gap:$stwo;min-width:0}
.ap-site-foot__label{font-size:12px;line-height:16px;font-weight:600;color:$mute}
.ap-site-foot__col ul{display:flex;flex-direction:column;gap:$sone;margin:0;padding:0;list-style:none}
.ap-site-foot__col a{color:$text;text-decoration:none}
.ap-site-foot__col a:hover{text-decoration:underline}
.ap-site-foot__about{margin:0;color:$mute}
.ap-site-foot__note{padding-top:$sfour;border-top:1px solid $line;color:$mute}
.ap-feature{display:grid;grid-template-columns:repeat(auto-fit, minmax(min(100%, $colmd), 1fr));align-items:center;gap:32px}
.ap-feature--start .ap-feature__figure{order:-1}
.ap-feature--stacked{grid-template-columns:1fr}
.ap-feature--stacked .ap-feature__figure{order:0}
.ap-feature__words{display:flex;flex-direction:column;gap:$sthree;min-width:0;max-width:$mtext}
.ap-feature__title{margin:0;font-size:28px;line-height:34px;font-weight:600}
.ap-feature--hero .ap-feature__title{font-size:40px;line-height:48px}
.ap-feature__text{font-size:15px;line-height:24px;color:$mute}
.ap-feature__text>p{margin:0}
.ap-feature__points{display:flex;flex-direction:column;gap:$stwo;margin:0;padding:0;list-style:none;font-size:15px;line-height:24px}
.ap-feature__points li{display:flex;gap:$stwo}
.ap-feature__points .ap-icon{margin-top:4px}
.ap-feature__points li{transition:color $mreveal}
.ap-feature__points.has-lit li{color:$mute}
.ap-feature__points.has-lit li.is-lit{color:$text}
.ap-feature__actions{display:flex;flex-wrap:wrap;align-items:center;gap:$sthree;padding-top:$stwo}
.ap-feature__figure{min-width:0}
.ap-dlbutton{display:inline-flex;align-items:center;gap:$sthree;padding:10px 20px 10px 16px;border-radius:$rmd;background:$accent;color:$on;text-decoration:none;font-size:15px;line-height:22px}
.ap-dlbutton:focus-visible{outline:0;box-shadow:$ring}
.ap-dlbutton__words{display:flex;flex-direction:column}
.ap-dlbutton__label{font-weight:600}
.ap-dlbutton__detail{font-size:12px;line-height:16px;opacity:0.8}
.ap-cutout{position:relative;flex:none;display:block;box-sizing:border-box;margin:0;padding:0;border:0;border-radius:4px;background:$chip;box-shadow:0 0 0 $hair $line;overflow:hidden;font:inherit;color:inherit}
.ap-cutout--round{border-radius:$pill}
.ap-cutout--waiting{background:$raised;box-shadow:none;border:$hair dashed $mute}
.ap-cutout--icon{display:flex;align-items:center;justify-content:center;background:$raised;box-shadow:none}
.ap-cutout--icon.ap-cutout--round{background:transparent}
.ap-cutout img{position:absolute;display:block;max-width:none}
.ap-cutout img.ap-cutout__cover{position:static;width:100%;height:100%;object-fit:cover}
button.ap-cutout{cursor:pointer}
button.ap-cutout:hover{box-shadow:0 0 0 $hair $text}
.ap-cutout:focus-visible{outline:0;box-shadow:$ring}
.ap-cutout.is-selected,button.ap-cutout.is-selected:hover{box-shadow:0 0 0 3px $accent}
.ap-cutout.is-focused,.ap-cutout.is-selected:focus-visible{box-shadow:$ring}
.ap-cutout--suggested::after{content:"";position:absolute;inset:0;z-index:$lraised;border:$hair dashed $mute;border-radius:inherit;pointer-events:none}
.ap-cutout-tile{position:relative;flex:none;display:inline-block;vertical-align:top}
.ap-cutout-tile>.ap-cutout{position:relative}
.ap-cutout__over{position:absolute;top:6px;left:6px;z-index:$lraised;display:flex}
.ap-cutout__badge{position:absolute;left:6px;bottom:6px;z-index:$lraised;padding:1px 6px;border-radius:4px;background:$panel;color:$text;font-family:$mono;font-size:11px;pointer-events:none}
.ap-facebox{position:absolute;display:block;box-sizing:border-box;margin:0;padding:0;border:$strong solid $panel;border-radius:4px;background:transparent;color:$text;font:inherit;text-align:left;box-shadow:0 0 0 $hair color-mix(in srgb,$text 55%,transparent)}
.ap-facebox--move{cursor:move;touch-action:none}
button.ap-facebox{cursor:pointer}
.ap-facebox--suggested{border-style:dashed}
.ap-facebox--none,.ap-facebox--unread{border-width:$hair;border-color:color-mix(in srgb,$panel 80%,transparent)}
.ap-facebox--unread{border-style:dotted}
.ap-facebox.is-active,button.ap-facebox:hover{border-width:$strong;border-color:$panel;box-shadow:0 0 0 $hair $text,inset 0 0 0 $hair $text}
.ap-facebox:focus-visible{outline:0;box-shadow:$ring}
.ap-facebox__label{position:absolute;left:calc(-1 * $strong);top:100%;margin-top:$sone;padding:0 6px;border-radius:4px;background:$panel;color:$text;font-size:12px;line-height:18px;white-space:nowrap;pointer-events:none}
.ap-facebox--suggested .ap-facebox__label{background:color-mix(in srgb,$accent 80%,transparent);color:$on}
.ap-dlbutton--md{gap:$stwo;padding:6px 14px 6px 12px;font-size:13px;line-height:20px}
.ap-film{display:flex;gap:$stwo;min-width:0;overflow-x:auto;overflow-y:hidden;scrollbar-width:thin}
.ap-film--centred{justify-content:safe center}
.ap-film__thumb{flex:0 0 var(--thumb-sm, 54px);padding:0;border:0;border-radius:$rsm;background:none;color:inherit;font:inherit;cursor:pointer}
.ap-film__thumb .ap-tile{width:100%}
.ap-titlebar{display:flex;align-items:center;gap:$sone;height:$caph;padding-left:$sthree;background:$bg;color:$text;user-select:none}
.ap-titlebar--tabs{height:auto;align-items:flex-end;padding:$stwo 0 0 $stwo}
.ap-titlebar__brand{display:flex;align-items:center;align-self:stretch;flex:none;padding-right:$stwo}
.ap-titlebar__brand--name{--wails-non-client-region:caption}
.ap-titlebar--tabs .ap-titlebar__brand{padding:0 $stwo 0 $sone}
.ap-titlebar__tabs{display:flex;flex:0 1 auto;min-width:0}
.ap-titlebar__drag{flex:1;align-self:stretch;min-width:$ssix;--wails-non-client-region:caption}
.ap-titlebar--tabs .ap-titlebar__drag{min-width:$capdrag}
.ap-titlebar__end{display:flex;align-items:center;gap:$sone;flex:none}
.ap-titlebar--tabs .ap-titlebar__end{align-self:stretch;min-width:$capend}
.ap-titlebar__fill{flex:1;align-self:stretch;--wails-non-client-region:caption}
.ap-titlebar__buttons{display:flex;align-self:flex-start;flex:none}
.ap-titlebar--tabs .ap-titlebar__buttons{margin-top:calc(-1 * $stwo)}
.ap-titlebar__btn{display:inline-flex;align-items:center;justify-content:center;width:$capw;height:$caph;padding:0;border:0;background:transparent;color:$text;cursor:default}
.ap-titlebar__btn:hover,.ap-titlebar__btn.is-hover{background:$raised}
.ap-titlebar__btn--close:hover,.ap-titlebar__btn--close.is-hover{background:$danger;color:$on}
.ap-titlebar__btn:focus-visible{outline:$ringin;outline-offset:-2px}
.ap-titlebar__btn--min{--wails-non-client-region:minimize}
.ap-titlebar__btn--max{--wails-non-client-region:maximize}
.ap-titlebar__btn--close{--wails-non-client-region:close}
.ap-reveal.is-armed{opacity:0;transform:translateY($rise);transition:opacity $mreveal,transform $mreveal;transition-delay:calc(var(--reveal-i, 0) * $mstagger)}
.ap-reveal.is-armed.is-shown{opacity:1;transform:none}
.ap-tilewall{display:flex;flex-direction:column;gap:$stwo;min-width:0;overflow:hidden;-webkit-mask-image:linear-gradient(90deg,transparent,#000 12%,#000 88%,transparent);mask-image:linear-gradient(90deg,transparent,#000 12%,#000 88%,transparent)}
.ap-tilewall__row{display:flex;gap:$stwo;width:max-content;animation:ap-drift $mdrift linear infinite}
.ap-tilewall__row--back{animation-direction:reverse}
.ap-tilewall:hover .ap-tilewall__row,.ap-tilewall.is-still .ap-tilewall__row{animation-play-state:paused}
.ap-tilewall__cell{flex:none}
@keyframes ap-drift{from{transform:translateX(0)}to{transform:translateX(calc(-50% - $stwo / 2))}}
.ap-showcase{display:flex;flex-direction:column;gap:$sthree;min-width:0}
.ap-showcase__tabs{display:flex;flex-wrap:wrap;gap:$sone}
.ap-showcase__tab{position:relative;display:inline-flex;align-items:center;gap:6px;height:$ctl;padding:0 12px;border:0;border-radius:$rsm;background:transparent;color:$mute;font:inherit;cursor:pointer}
.ap-showcase__tab:hover{background:$raised;color:$text}
.ap-showcase__tab.is-current{background:$chip;color:$text;font-weight:600}
.ap-showcase__tab:focus-visible{outline:0;box-shadow:$ring}
.ap-showcase__bar{position:absolute;left:12px;right:12px;bottom:3px;height:$strong;overflow:hidden;border-radius:1px}
.ap-showcase__fill{display:block;height:100%;background:$accent;transform:scaleX(0);transform-origin:left center;animation:ap-fill $mturn linear forwards}
.ap-showcase__fill.is-still{animation:none}
.ap-showcase.is-paused .ap-showcase__fill{animation-play-state:paused}
@keyframes ap-fill{to{transform:scaleX(1)}}
.ap-showcase__stage{display:grid;min-width:0}
.ap-showcase__slide,.ap-story__slide{grid-area:1/1;min-width:0;opacity:0;transform:scale(0.985);pointer-events:none;transition:opacity $mcross,transform $mcross}
.ap-showcase__slide.is-current,.ap-story__slide.is-current{opacity:1;transform:none;pointer-events:auto}
.ap-story{display:grid;grid-template-columns:minmax(0, 5fr) minmax(0, 7fr);gap:48px;align-items:start}
.ap-story--start .ap-story__stage{order:-1}
.ap-story--alternate{grid-template-columns:minmax(0, 1fr)}
.ap-story--alternate .ap-story__steps,.ap-story--alternate .ap-story__stage{grid-area:1/1}
.ap-story--alternate .ap-story__stage{width:calc((100% - 48px) * 2 / 3);transform:translateX(calc(50% + 48px));transition:transform $mcross}
.ap-story--alternate.is-flipped .ap-story__stage{transform:none}
.ap-story--alternate .ap-story__step>*{width:calc((100% - 48px) / 3)}
.ap-story--alternate .ap-story__step:nth-child(even){justify-content:flex-end}
.ap-story__steps{display:flex;flex-direction:column;margin:0;padding:0;list-style:none}
.ap-story__step{display:flex;align-items:center;min-height:calc(var(--story-frame, $storystep) + var(--story-text, 0px) + 48px);color:$mute;transition:color $mreveal}
.ap-story__step.is-current{color:$text}
.ap-story__step .ap-feature__figure{display:none}
.ap-story__stage{position:sticky;top:max($storytop, calc(50vh - var(--story-frame, 100vh) / 2));display:grid;min-width:0}
.ap-story__words{display:flex;flex-direction:column;min-width:0}
.ap-story__count{display:flex;align-items:center;gap:$stwo;margin-bottom:$sthree;font-family:$mono;font-size:12px;line-height:16px;color:$mute}
.ap-story__count b{font-weight:500;color:$text}
.ap-story__bar{position:relative;flex:0 0 64px;height:$strong;border-radius:$pill;background:$line;overflow:hidden}
.ap-story__bar::after{content:'';position:absolute;inset:0;background:$accent;transform:scaleX(var(--story-p, 0));transform-origin:left center}
.ap-story__step:not(.is-current) .ap-story__bar::after{transform:scaleX(0)}
.ap-story__stage{z-index:0}
.ap-story__glow{position:absolute;inset:-12%;z-index:-1;pointer-events:none}
.ap-story__glow>span{position:absolute;inset:0;background-size:cover;background-position:center;filter:blur($storyblur) saturate(2.4);opacity:0;transition:opacity $mcross}
.ap-story__glow>span.is-current{opacity:$storyglow}
.ap-story__slide{position:relative;overflow:hidden;border-radius:$rmd}
.ap-story__slide::after{content:'';position:absolute;inset:0;border-radius:inherit;box-shadow:inset 0 0 0 1px $line;pointer-events:none}
.ap-story__slide .ap-figure__caption{display:none}
.ap-story--lens .ap-story__slide .ap-figure__mark{display:none}
.ap-story__slide .ap-figure__frame{transform:scale(var(--story-z, 1));transform-origin:var(--story-x, 50%) var(--story-y, 50%);transition:transform $mlens,transform-origin $mlens}
.ap-story__spot{position:absolute;z-index:$lraised;width:400%;height:400%;transform:translate(-50%, -50%);background:radial-gradient(circle at center, transparent 0, transparent 72px, color-mix(in srgb, $text 24%, transparent) 200px);opacity:0;transition:opacity $mreveal,left $mlens,top $mlens;pointer-events:none}
.ap-story__spot.is-on{opacity:1}
.ap-story--stacked .ap-story__count{display:none}
.ap-story--stacked{grid-template-columns:minmax(0, 1fr)}
.ap-story--stacked .ap-story__stage{display:none}
.ap-story--stacked .ap-story__step{min-height:0;padding:$sixx 0;color:$text}
.ap-story--stacked .ap-story__step .ap-feature__figure{display:block}
.ap-story--stacked.ap-story--alternate .ap-story__step>*{width:auto;flex:1}
@media (max-width:900px){.ap-story{grid-template-columns:minmax(0, 1fr)}.ap-story__stage{display:none}.ap-story__count{display:none}.ap-story__step{min-height:0;padding:$sixx 0;color:$text}.ap-story__step .ap-feature__figure{display:block}.ap-story--alternate .ap-story__step>*{width:auto;flex:1}}
.ap-play{display:inline-flex;flex:none}
.ap-play>.ap-btn{height:calc($ctlsm + $sfour);background:$panel;box-shadow:0 0 0 $hair $line}
.ap-play>.ap-btn:focus-visible{box-shadow:$ring}
.ap-play>.ap-btn.is-idle{visibility:hidden}
.ap-play>.ap-btn:not(.is-resting) .ap-icon:nth-child(2),.ap-play>.ap-btn.is-resting .ap-icon:nth-child(1){display:none}
.ap-play--compact>.ap-btn:not(.is-over){width:calc($ctlsm + $sfour);padding:0}
.ap-play--compact>.ap-btn:not(.is-over)>span{position:absolute;clip-path:inset(50%)}
.ap-ftiles{min-width:0}
.ap-ftiles__grid{display:grid;grid-template-columns:repeat(12, minmax(0, 1fr));gap:$sthree}
.ap-ftile{grid-column:span 7;position:relative;isolation:isolate;display:flex;flex-direction:column;justify-content:space-between;gap:$ssix;min-width:0;padding:$stwo;border-radius:$rlg;background:$panel}
.ap-ftile:nth-child(4n+2),.ap-ftile:nth-child(4n+3){grid-column:span 5}
.ap-ftiles--stacked .ap-ftile:nth-child(n){grid-column:1/-1}
.ap-ftile>.ap-feature__words{padding:$sfour $sfour 0}
.ap-ftile .ap-figure__frame{height:calc($thumblg + $ssix + $sfour)}
.ap-ftile__light{display:none}
@media (hover:hover){.ap-ftiles.has-light .ap-ftile__light{position:absolute;inset:0;z-index:-1;display:block;overflow:hidden;border-radius:inherit}}
.ap-ftile__light::after{content:'';position:absolute;inset:$strong;border-radius:calc($rlg - $strong);background:$panel}
.ap-ftile__light i{position:absolute;left:calc($pside * -1);top:calc($pside * -1);width:calc($pside * 2);height:calc($pside * 2);background:radial-gradient(closest-side, $accent, transparent);opacity:0;transition:opacity $mreveal}
.ap-ftile:hover .ap-ftile__light i{opacity:1}
.ap-ftiles__control{position:sticky;bottom:$sthree;z-index:$lraised;display:flex;justify-content:flex-end;padding-top:$sthree;pointer-events:none}
.ap-ftiles__control:has(.is-over){position:static}
.ap-ftiles__control .ap-btn{pointer-events:auto}
@media (max-width:900px){.ap-ftile:nth-child(n){grid-column:1/-1}}
@media (max-width:640px){.ap-ftiles__control .ap-btn:not(.is-over){width:calc($ctlsm + $sfour);padding:0}.ap-ftiles__control .ap-btn:not(.is-over)>span{position:absolute;clip-path:inset(50%)}}
.ap-trydemo{display:flex;flex-direction:column;gap:$sthree;min-width:0}
.ap-trydemo__samples{display:flex;flex-wrap:wrap;align-items:center;gap:$stwo}
.ap-trydemo__samples>.ap-play{margin-left:auto}
.ap-trydemo__label{color:$mute}
.ap-trydemo__grid{display:grid;grid-template-columns:repeat(auto-fill, minmax($thumbmd, 1fr));gap:$stwo}
.ap-trydemo__cell{min-width:0;transition:opacity $mreveal}
.ap-trydemo__cell.is-out{opacity:$cut}
.ap-trydemo__count{min-height:20px;color:$mute;font-family:$mono;font-size:12px}
@media (prefers-reduced-motion:reduce){.ap-reveal.is-armed{opacity:1;transform:none;transition:none}.ap-tilewall__row{animation:none}.ap-showcase__fill{animation:none}.ap-showcase__slide,.ap-story__slide,.ap-story__step,.ap-story__stage,.ap-trydemo__cell,.ap-story__spot,.ap-story__glow>span,.ap-feature__points li{transition:none}.ap-story__slide .ap-figure__frame{transform:none;transition:none}}
.ap-bframe{display:flex;flex-direction:column;gap:$stwo;min-width:0}
.ap-bframe--panel{padding:$sthree;border-radius:$rlg;background:$panel;box-shadow:0 0 0 1px $line}
.ap-bframe__head{display:flex;align-items:center;gap:$stwo;min-height:$ctlsm;color:$text}
.ap-bframe__heading{flex:1 1 auto;min-width:0;display:flex}
.ap-bframe__fold{flex:1 1 auto;min-width:0;display:flex;align-items:center;gap:$stwo;padding:0;border:0;border-radius:$rsm;background:transparent;color:inherit;font:inherit;text-align:left;cursor:pointer}
.ap-bframe__title{flex:1 1 auto;min-width:0;font-weight:600;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ap-bframe__title--l2{font-size:15px;line-height:22px}
.ap-bframe__view{margin-left:$stwo;font-weight:400;color:$mute}
.ap-bframe__wait{color:$mute;font-size:12px}
.ap-bframe__body{display:flex;flex-direction:column;gap:$sthree;min-width:0}
.ap-bframe__body.is-waiting{opacity:$cut}
.ap-bframe__skeleton{display:flex;flex-direction:column;gap:$stwo}
.ap-bframe__skeleton span{display:block;height:12px;border-radius:$rsm;background:$raised}
.ap-bframe__skeleton span:nth-child(2){width:80%}
.ap-bframe__skeleton span:nth-child(3){width:55%}
.ap-bframe__state{display:flex;align-items:flex-start;gap:$sthree;padding:$sthree;border-radius:$rmd;background:$raised}
.ap-bframe__state--danger>.ap-icon{color:$danger}
.ap-bframe__state--warn>.ap-icon{color:$warn}
.ap-bframe__state--idle>.ap-icon{color:$mute}
.ap-bframe__statetext{flex:1 1 auto;min-width:0;display:flex;flex-direction:column;gap:$sone}
.ap-bframe__statetitle{font-weight:600}
.ap-bframe__reason{color:$mute}
.ap-bframe__from{color:$mute;font-size:12px}

.ap-imap{margin:0;display:flex;flex-direction:column;gap:$stwo;min-width:0}
.ap-imap__stage{position:relative;width:100%;border-radius:$rmd;overflow:visible}
.ap-imap__img{position:absolute;inset:0;width:100%;height:100%;border-radius:$rmd;object-fit:contain;overflow:hidden}
.ap-imap__layer{position:absolute;inset:0;width:100%;height:100%;overflow:visible}
.ap-imap__spot{fill:transparent;stroke:$panel;stroke-width:1.5;vector-effect:non-scaling-stroke;cursor:pointer;outline:0}
.ap-imap__spot.is-on{fill:rgba(255,255,255,0.18);stroke:$accent;stroke-width:2}
.ap-imap__spot.is-focus{stroke:$accent;stroke-width:3}
.ap-imap__tip{position:absolute;z-index:$lfloat;display:flex;flex-direction:column;gap:$sone;max-width:220px;padding:$stwo;border-radius:$rmd;background:$panel;color:$text;box-shadow:$sfloat;pointer-events:none}
.ap-imap__preview{width:120px;height:90px;border-radius:$rsm}
.ap-imap__caption{color:$mute;font-size:12px}
.ap-imap__zoom{position:absolute;top:$stwo;right:$stwo;z-index:$lraised}
.ap-imap.is-zoom .ap-imap__img{cursor:zoom-in}

.ap-lightbox{display:flex;flex-direction:column;gap:$sthree;max-width:calc(100vw - 2 * $ssix);max-height:calc(100vh - 2 * $ssix);padding:$sfour;border:0;border-radius:$rlg;background:$panel;color:$text;box-shadow:$sdialog;box-sizing:border-box}
.ap-lightbox__head{display:flex;align-items:center;gap:$stwo;min-width:0}
.ap-lightbox__title{flex:1 1 auto;min-width:0;font-weight:600;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.ap-lightbox__stage{display:flex;min-width:0;min-height:0;max-height:calc(100vh - 8 * $ssix);overflow:auto;border-radius:$rmd;background:$raised;cursor:zoom-in;outline:0}
.ap-lightbox__stage:focus-visible{outline:$ringin;outline-offset:-2px}
.ap-lightbox__stage.is-actual{cursor:grab}
.ap-lightbox__stage.is-panning{cursor:grabbing}
.ap-lightbox__img{display:block;flex:none;margin:auto;max-width:100%;max-height:calc(100vh - 8 * $ssix);user-select:none;-webkit-user-drag:none}
.ap-lightbox__stage.is-actual .ap-lightbox__img{max-width:none;max-height:none}
.ap-lightbox__caption{color:$mute;font-size:12px;line-height:16px}

.ap-chart{margin:0;display:flex;flex-direction:column;gap:$stwo;min-width:0}
.ap-chart__head{display:flex;flex-wrap:wrap;align-items:center;gap:$stwo $sthree}
.ap-chart__title{flex:1 1 auto;font-weight:600}
.ap-chart__legend{display:flex;flex-wrap:wrap;gap:$sthree;color:$mute;font-size:12px}
.ap-chart__key{display:inline-flex;align-items:center;gap:6px}
.ap-chart__key i{display:block;width:10px;height:10px;border-radius:2px}
.ap-chart__plot{width:100%;min-width:0;overflow:hidden}
.ap-chart__svg{display:block}
.ap-chart__grid{stroke:$line;stroke-width:1;stroke-dasharray:2 3}
.ap-chart__axis{stroke:$mute;stroke-width:1}
.ap-chart__tick{fill:$mute;font-size:11px;font-family:$mono}
.ap-chart__value{fill:$text;font-size:12px;font-weight:600;paint-order:stroke;stroke:$panel;stroke-width:4px}
.ap-chart__mark{outline:0;cursor:pointer}
.ap-chart__mark.is-focus,.ap-chart__mark:focus-visible{stroke:$panel;stroke-width:2}
.ap-chart__axislabel{color:$mute;font-size:12px}
.ap-chart__key i.is-second{background:transparent;box-shadow:inset 0 0 0 $strong currentColor}
.ap-chart__line--second{stroke-dasharray:$cdash}
.ap-chart__mark--hollow{fill:$panel;stroke-width:2}
.ap-chart__mark--hollow.is-focus,.ap-chart__mark--hollow:focus-visible{stroke-width:3}

.ap-canvas{position:relative;border-radius:$rmd;box-shadow:0 0 0 1px $line;overflow:hidden;background:$panel}
.ap-canvas.is-focus{box-shadow:$ring}
.ap-canvas__content{position:absolute;inset:0;overflow:hidden}
.ap-canvas__from{position:absolute;right:$stwo;bottom:$stwo;display:none;align-items:center;gap:$sone;padding:2px 6px;border-radius:$rsm;background:$panel;color:$mute;font-size:11px;box-shadow:0 0 0 1px $line}
.ap-canvas.is-hover .ap-canvas__from,.ap-canvas:hover .ap-canvas__from{display:inline-flex}
.ap-canvas__hint{position:absolute;left:$stwo;bottom:$stwo;padding:2px 6px;border-radius:$rsm;background:$accent;color:$on;font-size:11px}
.ap-canvas__limit{position:absolute;left:0;right:0;bottom:0;height:3px;background:$warn}

.ap-perms{display:flex;flex-direction:column;gap:$sthree;min-width:0}
.ap-perms__group{display:flex;flex-direction:column;gap:$sone}
.ap-perms__title{font-size:12px;font-weight:600;color:$mute}
.ap-perms__row{display:grid;grid-template-columns:auto minmax(0,1fr) auto;align-items:start;gap:$stwo $sthree;padding:6px $stwo;border-radius:$rsm}
.ap-perms__row.is-added{background:$raised;box-shadow:inset 3px 0 0 $warn}
.ap-perms__mark{margin-top:2px;color:$mute}
.ap-perms__text{display:flex;flex-direction:column;min-width:0}
.ap-perms__label{display:inline-flex;align-items:center;gap:6px}
.ap-perms__write{color:$warn}
.ap-perms__new{padding:0 6px;border-radius:$pill;background:$warn;color:$on;font-size:11px;font-weight:600;line-height:16px}
.ap-perms__line{color:$mute}
.ap-perms__id{color:$mute;white-space:nowrap}
.ap-perms__summary{color:$text}
.ap-perms__none{color:$mute;padding:6px $stwo}
.ap-perms--long{gap:0}
.ap-perms--long>.ap-field{margin-bottom:$stwo}
.ap-perms--long>.ap-perms__summary{margin-bottom:$stwo}
.ap-perms__group--fold{gap:0;border-top:1px solid $line}
.ap-perms__group--fold:last-child{border-bottom:1px solid $line}
.ap-perms__head{display:grid;grid-template-columns:auto minmax(0,1fr) auto;align-items:center;gap:$stwo $sthree;min-height:36px;padding:2px $stwo}
.ap-perms__head .ap-perms__mark{width:16px}
.ap-perms__fold{display:inline-flex;align-items:center;gap:6px;justify-self:start;min-width:0;min-height:$ctlsm;margin-left:-6px;padding:0 8px 0 6px;border:0;border-radius:$rsm;background:transparent;color:$text;font:inherit;cursor:pointer}
.ap-perms__fold:hover{background:$raised}
.ap-perms__fold .ap-perms__title{font-size:13px;color:$text}
.ap-perms__given{color:$mute;white-space:nowrap;font-variant-numeric:tabular-nums}
.ap-perms__rows{display:flex;flex-direction:column;gap:$sone;padding:0 0 $stwo}
.ap-perms__more{padding:0 $stwo 0 calc($stwo + 16px + $sthree);margin-left:-8px}

.ap-trust{display:inline-flex;align-items:center;gap:6px;max-width:100%;padding:0 8px;height:22px;border-radius:$pill;background:$raised;color:$mute;font-size:12px;white-space:nowrap}
.ap-trust--signed{color:$text}
.ap-exticon{display:inline-flex;align-items:center;justify-content:center;flex:none;color:$text;overflow:hidden}
.ap-exticon img{display:block;width:100%;height:100%;object-fit:contain}
.ap-exticon--tile{border-radius:$rsm;background:$chip}
.ap-exticon--tile.ap-exticon--pic{background:$panel;box-shadow:inset 0 0 0 1px $line}
.ap-trust--verified,.ap-trust--reviewed{background:$chip;color:$text;font-weight:600}
.ap-trust--reviewed .ap-icon{color:$ok}
.ap-trust--unsigned .ap-icon{color:$warn}
.ap-trust--refused,.ap-trust--revoked{color:$danger;font-weight:600;box-shadow:inset 0 0 0 1px $danger;background:transparent}
.ap-trust__detail{font-weight:400;color:$mute;overflow:hidden;text-overflow:ellipsis}

.ap-toast__from{opacity:.7;font-size:12px}
.ap-dialog__from{margin-right:auto;align-self:center;color:$mute;font-size:12px}
.ap-dialog__help{margin-right:auto;align-self:center}
.ap-dialog__start{display:flex;align-items:center;gap:$stwo;min-width:0;margin-right:auto}
.ap-dialog__start>.ap-dialog__from,.ap-dialog__start>.ap-dialog__help{margin-right:0}

.ap-chooser{display:flex;flex-direction:column;gap:$stwo;min-width:0;color:$text}
.ap-chooser__top{display:flex;flex-wrap:wrap;align-items:center;gap:$stwo}
.ap-chooser__crumbs{flex:1 1 240px}
.ap-chooser__find{flex:0 1 $colxs;min-width:$colxs}
.ap-chooser__list{display:flex;flex-direction:column;gap:$shalf;box-sizing:border-box;height:calc(var(--ap-chooser-rows, 9) * ($rowh + $shalf) + $stwo);padding:$sone;border-radius:$rmd;background:$panel;box-shadow:inset 0 0 0 $hair $line;overflow-y:auto}
.ap-chooser__list.is-state{justify-content:center}
.ap-chooser__list .ap-tabstate{padding:$sfour}
.ap-chooser__row{flex:none}
.ap-chooser__row:focus-visible{box-shadow:none;outline:$ringin;outline-offset:-2px}
.ap-chooser__row.is-current:focus-visible{box-shadow:inset 3px 0 0 $accent}
.ap-chooser__thumb{flex:none;width:$ctlxs;height:$ctlxs;margin:0 -2px;border-radius:4px;background:$cool;overflow:hidden}
.ap-chooser__thumb--warm{background:$warm}
.ap-chooser__thumb img{display:block;width:100%;height:100%;object-fit:cover}
.ap-chooser__note{color:$mute;font-size:12px;line-height:16px}

.ap-extcard{position:relative;display:flex;flex-direction:column;gap:$stwo;min-width:0;box-sizing:border-box;padding:$sthree;border-radius:$rmd;background:$raised;color:$text}
.ap-extcard:hover{box-shadow:inset 0 0 0 $hair $line}
.ap-extcard:has(.ap-extcard__open:focus-visible),.ap-extcard.is-focus{box-shadow:$ring}
.ap-extcard.is-muted .ap-extcard__open,.ap-extcard.is-muted .ap-extcard__line{color:$mute}
.ap-extcard__head{display:flex;align-items:center;gap:$sthree;min-width:0}
.ap-extcard__names{display:flex;flex-direction:column;min-width:0}
.ap-extcard__open{display:block;min-width:0;max-width:100%;padding:0;border:0;background:transparent;color:$text;font:inherit;font-weight:600;text-align:left;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;cursor:pointer}
.ap-extcard__open:focus-visible{outline:0;box-shadow:none}
.ap-extcard__open::after{content:"";position:absolute;inset:0;border-radius:inherit}
.ap-extcard__by{color:$mute;font-size:12px;line-height:16px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.ap-extcard__line{display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical;overflow:hidden;min-height:40px}
.ap-extcard__foot{display:flex;flex-wrap:wrap;align-items:center;gap:$stwo;margin-top:auto}
.ap-extcard__state{flex:1 1 auto;min-width:0}
.ap-extcard__action{position:relative;z-index:$lraised;margin-left:auto}
.ap-extcard--row{flex-direction:row;align-items:center;gap:$sthree;padding:$stwo $sthree}
.ap-extcard--row .ap-extcard__head{flex:0 1 $colmd}
.ap-extcard--row .ap-extcard__line{flex:1 1 0;-webkit-line-clamp:1;min-height:0;color:$mute}
.ap-extcard--row .ap-extcard__foot{flex:none;flex-wrap:nowrap;margin-top:0}
.ap-extcard--row .ap-extcard__state{flex:none}
.ap-extcard--lg{gap:$sthree;padding:$sfour}
.ap-extcard--lg .ap-extcard__head{gap:$sfour}
.ap-extcard--lg .ap-extcard__open{font-size:15px;line-height:22px}
.ap-extcard--lg .ap-extcard__by{font-size:13px;line-height:20px}
.ap-extcard__asks{display:flex;flex-wrap:wrap;gap:$sone $sthree;margin:0;padding:0;list-style:none;color:$mute;font-size:12px;line-height:16px}
.ap-extcard__asks li{display:inline-flex;align-items:center;gap:$sone;white-space:nowrap}
.ap-extcard--list{flex-direction:row;align-items:center;gap:$sthree;min-height:56px;padding:$stwo $sthree}
.ap-extcard--list .ap-extcard__head{flex:0 1 $colmd}
.ap-extcard--list .ap-extcard__line{flex:1 1 0;-webkit-line-clamp:1;min-height:0;color:$mute}
.ap-extcard--list .ap-extcard__foot{flex:none;flex-wrap:nowrap;margin-top:0}
.ap-extcard--list .ap-extcard__state{flex:none}
.ap-extcard__toggle{position:relative;z-index:$lraised;display:inline-flex}

.ap-setrow{display:flex;flex-wrap:wrap;align-items:center;gap:$stwo $sfour;min-width:0;box-sizing:border-box;color:$text}
.ap-setrow--raised{padding:$stwo $sthree;border-radius:$rmd;background:$raised}
.ap-setrow--plain{padding:$stwo 0}
.ap-setrow__text{flex:1 1 $colmd;min-width:0;display:flex;flex-direction:column;gap:$shalf}
.ap-setrow__title{font-weight:500;cursor:default}
.ap-setrow__hint{max-width:$meas;color:$mute;font-size:12px;line-height:16px}
.ap-setrow__more{display:flex;flex-direction:column;align-items:flex-start;gap:$sone;max-width:$meas;margin-top:$sone}
.ap-setrow__control{flex:none;display:flex;align-items:center;gap:$stwo;margin-left:auto}
.ap-setrow.is-disabled .ap-setrow__title{color:$mute}

.ap-spark{display:inline-block;flex:none;vertical-align:middle;color:$text;overflow:visible}
.ap-spark__line{fill:none;stroke:currentColor;stroke-width:1.5;stroke-linejoin:round;stroke-linecap:round}
.ap-spark__dot,.ap-spark__bar{fill:currentColor}
.ap-spark__limit{stroke:$mute;stroke-width:1;stroke-dasharray:2 2}
.ap-spark--warn{color:$warn}
.ap-spark--danger{color:$danger}
.ap-spark--empty{box-sizing:border-box;border-bottom:$hair dashed $line}

.ap-layoutmap{display:inline-flex;flex-direction:column;gap:$sone;margin:0;flex:none}
.ap-layoutmap__grid{display:grid;gap:1px;padding:1px;box-sizing:border-box;background:$line;border-radius:$rsm;overflow:hidden}
.ap-layoutmap__cell{min-width:0;min-height:0}
.ap-layoutmap__cell.is-marked{box-shadow:inset 0 0 0 2px $warn}
.ap-layoutmap__caption{color:$mute;font-size:12px;line-height:16px}
"""
css = re.sub(r"\$([a-z]+)", lambda m: T[m.group(1)], CSS)
assert "$" not in css and "</style" not in css
open(os.path.join(comp, "bundle.css"), "w", encoding="utf-8", newline="\n").write(css)

ICON_NAMES = ['search', 'close', 'folder', 'check', 'chevron-down', 'chevron-right', 'chevron-left', 'arrow-left', 'arrow-right', 'arrow-up',
              'plus', 'pause', 'play', 'lock', 'tag', 'image', 'trash',
              'pin', 'star', 'heart', 'heart-filled', 'bookmark', 'images', 'palette', 'brush', 'pencil', 'user', 'users', 'camera', 'film',
              'book', 'flag', 'box', 'home', 'download', 'cloud', 'sparkle', 'eye', 'layers',
              'rotate-left', 'rotate-right', 'flip-horizontal', 'flip-vertical', 'zoom-in', 'zoom-out', 'speaker', 'speaker-off', 'subtitles', 'full-screen', 'exit-full-screen', 'alert', 'file',
              'find-similar', 'mask', 'target', 'info', 'minimise', 'maximise', 'restore', 'dimensions', 'help', 'menu', 'external',
              'extension', 'shield', 'key', 'refresh', 'more', 'terminal']
PIN_ICONS = ['folder', 'star', 'heart', 'bookmark', 'pin', 'image', 'images', 'palette', 'brush', 'pencil', 'user', 'users',
             'camera', 'film', 'book', 'flag', 'tag', 'box', 'home', 'download', 'cloud', 'sparkle', 'eye', 'layers']
assert all(n in ICON_NAMES for n in PIN_ICONS)
JS_NAMES = "[" + ",".join("'%s'" % n for n in ICON_NAMES) + "]"
JS_PINS = "[" + ",".join("'%s'" % n for n in PIN_ICONS) + "]"

# name: (group, height, summary-or-None (keep existing README), props table rows, d.ts body, preview JS expression)
P = {}
def add(name, group, height, props, js, summary=None, rules=None):
    P[name] = dict(group=group, height=height, props=props, js=js, summary=summary, rules=rules)

add("Button", "Actions", 170, [
    ("variant", "'primary' | 'quiet' | 'plain' | 'danger'", "Default `quiet`."),
    ("size", "'md' | 'sm' | 'xs'", "32, 28 or 24px tall. Default `md`."),
    ("shape", "'round'", "44px round button, for previous and next in the viewer."),
    ("icon", "IconName", "Icon before the label."),
    ("iconOnly", "boolean", "Square button; give it an `aria-label`."),
    ("pressed", "boolean", "Makes it a toggle, with `aria-pressed`: the `chip` fill and 600 weight while `true`. Leave out for a button that is not a toggle."),
    ("expanded", "boolean", "A button that shows and hides something, such as LicenceBlock's `Read the licence`: says `aria-expanded`, `true` while it is shown. No change to the look. Leave out for a plain button."),
    ("disabled", "boolean", "Cannot act now. With `reason`, it stays in the tab order (`aria-disabled`, presses ignored) so the keyboard reaches the reason; without one it is natively disabled and skipped."),
    ("reason", "string", "Why it cannot act now, for a `disabled` button whose reason matters (Find similar outside the library, Like this palette with no palette yet): the tooltip, and the button's description (`aria-describedby`) a screen reader reads on focus. The look stays the disabled look (board 179)."),
    ("busy", "boolean", "Its press is under way (an extension's action waiting for its reply): a small turning ring in place of the icon, the label kept, `aria-busy`, presses ignored; the look stays the button's, not the disabled look. The rest of the screen stays usable (board 198)."),
    ("muted", "boolean", "Words in `mute`, for an action that leads nowhere now but is not disabled."),
    ("type", "'button' | 'submit'", "Default `button`; `submit` inside a form."),
    ("title", "string", "Tooltip."),
    ("aria-label", "string", "Names an icon-only button."),
    ("onClick", "() => void", ""),
    ("children", "ReactNode", "The label: say what happens."),
], """col(row(h(A.Button,{variant:'primary'},'Primary'),h(A.Button,null,'Quiet'),h(A.Button,{variant:'plain'},'Plain'),h(A.Button,{variant:'danger'},'Delete'),h(A.Button,{disabled:true},'Disabled'),h(A.Button,{icon:'find-similar',disabled:true,reason:'Find similar works on pictures in the library: add this folder first'},'Find similar')),
row(h(A.Button,{variant:'primary',size:'sm'},'Small primary'),h(A.Button,{size:'sm'},'Small quiet'),h(A.Button,{icon:'search',iconOnly:true,'aria-label':'Search'}),h(A.Button,{variant:'plain',icon:'close',iconOnly:true,'aria-label':'Close'}),h(A.Button,{icon:'folder'},'Add folder')),
row(h(A.Button,{variant:'plain',icon:'heart',pressed:false,title:'Add to favourites'},'Favourite'),h(A.Button,{variant:'plain',icon:'heart-filled',pressed:true,title:'Take it out of favourites'},'Favourite')))""")

add("SegmentedControl", "Actions", 70, [
    ("options", "string[] | {value, label, disabled?, title?}[]", "Two to four choices. A comma-separated string also works. `title` is a choice's tooltip: its key where it has one (View: Grid (Ctrl 1), board 157), or for a choice that cannot be made now, `disabled` and greyed, why (Meaning without the text model, board 96)."),
    ("value", "string", "Chosen value. Leave out to let it keep its own state."),
    ("defaultValue", "string", "First option if left out."),
    ("onChange", "(value: string) => void", ""),
    ("fill", "boolean", "Stretch to the width of the container, segments equal."),
    ("aria-label", "string", "What is being chosen: it names the radio group."),
], """h(A.SegmentedControl,{options:['Grid','List','Details'],'aria-label':'View'})""",
    "A choice between two to four values, drawn as one track of segments.",
    ["A radio group (board 167): the track is `radiogroup` named by `aria-label`, each segment a `radio` with `aria-checked`. One Tab stop, the chosen segment (the first that can be chosen when none is); Left and Up, Right and Down move and choose at once, past a disabled choice and round the ends; Home and End go to the first and last.",
     "The chosen segment is the `chip` fill and 600 on the `raised` track; a disabled one is greyed and skipped by the arrows, with `title` saying why.",
     "`fill` stretches it to its container, the segments equal. More than four choices are a MenuButton."])

add("Switch", "Actions", 90, [
    ("checked", "boolean", "Leave out to let it keep its own state."),
    ("defaultChecked", "boolean", ""),
    ("label", "string", "Sits to the right; part of the click target."),
    ("aria-label", "string", "Names the switch when it has no label."),
    ("id", "string", "Set by SettingRow's `controlId`, so the row's title is its label."),
    ("aria-describedby", "string", "Set by SettingRow: the hint under the title."),
    ("disabled", "boolean", ""),
    ("title", "string", "The tooltip: its key where it has one (Zoom and move together (L), board 220)."),
    ("onChange", "(checked: boolean) => void", ""),
], """col(h(A.Switch,{defaultChecked:true,label:'Show hidden files'}),h(A.Switch,{label:'Pause background work on battery'}))""",
    "An on/off setting that takes effect at once.",
    ["34 by 20px. On is `accent` with an `on-accent` knob; off is `mute` with a `panel` knob.",
     "Use for settings that apply immediately. For a choice that applies when a button is pressed, use Checkbox."])

add("Checkbox", "Actions", 90, [
    ("checked", "boolean | 'mixed'", "`mixed` when it stands for several items and only some are ticked. Leave out to let it keep its own state."),
    ("defaultChecked", "boolean | 'mixed'", ""),
    ("label", "string", ""),
    ("children", "ReactNode", "In place of `label`, such as a kind's icon and name in Choose tags (board 89)."),
    ("aria-label", "string", "Names the box when it has no label."),
    ("disabled", "boolean", ""),
    ("onChange", "(checked: boolean) => void", "Called with the state a click asks for: a mixed box asks for `true`."),
    ("onPicture", "boolean", "The box sits on a picture (Review's tick on a tile): an unticked box gets the `panel` fill, so it shows on any picture."),
], """col(h(A.Checkbox,{defaultChecked:true,label:'Keep tags from removed copies'}),h(A.Checkbox,{label:'Also search file names'}),h(A.Checkbox,{defaultChecked:'mixed',label:'All 38'}),h('div',{style:{padding:8,borderRadius:6,background:'var(--thumb-cool)'}},h(A.Checkbox,{onPicture:true,'aria-label':'Pick this file'})))""",
    "A choice that applies when a button is pressed, or one of several selected items.",
    ["16px box, 4px corners. Checked is `accent` with an `on-accent` tick; unchecked is a 1.5px `mute` outline.",
     "Mixed is `accent` with an `on-accent` dash, for a box that stands for several items when some are ticked and some not, such as \"All 38\". It says `aria-checked=\"mixed\"`.",
     "A click on a mixed box ticks it, and so all it stands for; the next click unticks them all. Space does the same.",
     "The label sits to the right and is part of the click target.",
     "Ticks on pictures (Review's files, board 109) are a list's multi-selection where the screen starts some ticked: a click on the box, Ctrl and a click on the tile, or Space ticks or unticks one; Shift and a click gives every picture from the one ticked or unticked last to this one that same state, so a run is ticked or unticked alike; Shift with an arrow key gives it to each picture the cursor passes; Ctrl+A ticks every one. Pictures outside the run keep their ticks, and Esc never unticks: ticks are answers being made, not a selection.",
     "On a picture (`onPicture`) an unticked box has the `panel` fill; a screen never fills it in its own stylesheet."])

add("Field", "Inputs", 420, [
    ("label", "string", "Shown above in `mute`. Without one, pass `aria-label`."),
    ("aria-label", "string", "Names the field when it has no label; default the placeholder."),
    ("value", "string", "With `onChange` it is controlled; without, it is the starting text."),
    ("placeholder", "string", "An example, never the label."),
    ("error", "string", "The reason, shown under the field in `danger`."),
    ("hint", "string", "Shown under the field in `mute`; hidden while there is an error."),
    ("below", "'line' | 'float'", "Where the error or the hint goes: a line under the field (default), or `float`, lying over what is below so a bar keeps its height."),
    ("search", "boolean", "Search look: magnifier icon and `radius-md`."),
    ("rounded", "boolean", "`radius-md` without the magnifier, for the address bar."),
    ("keyHint", "string", "Key hint at the right edge, such as `Ctrl K`."),
    ("size", "'md' | 'lg'", "32 or 40px tall. `lg` is for the one main search of a screen."),
    ("multiline", "boolean", "A note field, several lines tall."),
    ("rows", "number", "With `multiline`: the note field's height in lines of text (20px each), for a field that wants more or fewer than the default three."),
    ("maxLength", "number", "The most characters it takes, counted as a person counts them (code points, so an emoji is one); typing stops there and a longer paste is cut. A form still says the limit in the hint or the error."),
    ("numeric", "boolean", "A number: the keyboard's number layout (`inputmode=decimal`), tabular figures, no spelling check, and only what can be part of a number is taken as typed (digits, one sign, one point or comma); anything else leaves the text as it was. Whether the number is in range is the parent's check, shown as `error`."),
    ("disabled", "boolean", "Cannot be typed in now (a form's field the extension turned off): natively disabled and skipped by Tab, its text and placeholder in `mute`; the well keeps its fill. Not for a field whose text is still loading: that is `readOnly`."),
    ("ground", "'panel'", "Use on a `raised` surface, so the well stays visible."),
    ("icon", "IconName", "Icon at the left edge."),
    ("spellcheck", "boolean", "Off for paths and other text that is not prose."),
    ("secret", "boolean", "A key or another secret: its characters hidden as typed."),
    ("children", "ReactNode", "Chips shown inside the well before the text, for active filters."),
    ("readOnly", "boolean", "Shown but not yet to be typed in: the text it holds is still being read (the viewer's note until the stored note has come). No look of its own."),
    ("control", "ReactNode", "A form's field that is not typed in: another control in place of the well (a MenuButton with a value, a SegmentedControl, a Picker, a Switch, a Checkbox, a Slider), under the label, with the error or the hint under it as a text field has them. It is a group named by the label (none when the control names itself, as a Switch does) and described by the error or the hint line, `aria-invalid` while there is an error. Only label, hint and error are read with it."),
    ("onChange", "(value: string) => void", ""),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:12,maxWidth:420}},h(A.Field,{search:true,placeholder:'Search tags, names, or describe an image',keyHint:'Ctrl K'}),h(A.Field,{label:'Label',value:'Typed value'}),h(A.Field,{label:'Note',multiline:true,value:'',hint:'Kept with the file. Saved as you type.'}),h(A.Field,{label:'New name',value:'ref:final?.jpg',error:'A name cannot contain : or ?'}),h('div',{style:{display:'flex',gap:12}},h(A.Field,{label:'Concurrent checks',numeric:true,value:'4',hint:'1 to 16'}),h(A.Field,{label:'Timeout',numeric:true,value:'30',disabled:true})),h(A.Field,{label:'Message',multiline:true,rows:2,maxLength:200,value:'',placeholder:'Shown at the top of the report'}),h(A.Field,{label:'Folder to check',error:'Choose a folder.',control:h(A.Picker,{fill:true,value:'Choose a folder'})}))""")

add("Chip", "Inputs", 150, [
    ("variant", "'tag' | 'suggested' | 'filter' | 'excluded'", "Default `tag` (confirmed by a person)."),
    ("confidence", "number", "0 to 100; shown on a suggested tag."),
    ("count", "string", "How many images carry the tag, as text the screen formatted (`2,104`)."),
    ("muted", "boolean", "For a suggestion below the review threshold."),
    ("onClick", "() => void", "Makes the name a press: a click, Enter or Space. The cross stays a control of its own for the pointer; the chip is one stop for Tab, and Backspace on the press does what the cross does, Delete does not."),
    ("pressLabel", "string", "Names the press when the name alone does not say what it does."),
    ("pressIcon", "'check' | 'plus' | 'search'", "What the press does, drawn: a 12px icon in `mute` after the name (and its confidence), `text` on hover and focus. `check` confirms a suggestion, `plus` puts the tag on every picked file, `search` filters by it. A chip whose press acts on files shows it always, so a click that changes tags never looks like a label (board 171); give `pressLabel` too, as `Confirm long hair`."),
    ("onRemove", "() => void", "Adds the remove button."),
    ("removeLabel", "string", "Names the remove button. Default `Remove tag`."),
    ("swatch", "string", "A colour as `#rrggbb`: a 12px Swatch before the name, for a colour in the search line."),
    ("kind", "string", "The tag's kind in words, before the name in `mute`, where tags of several kinds are mixed: `artist`, `person`. Never a colour."),
    ("warning", "boolean", "A warning mark in `warn` before the name: something about the tag waits for the owner's answer."),
    ("warningLabel", "string", "What the mark means, in words; its tooltip and accessible name, such as `Named as an artist on 34 files`. Required with `warning`."),
    ("title", "string", "Tooltip of the chip: where the tag or name came from."),
    ("onContextMenu", "(event: MouseEvent) => void", "A right click, such as for the menu of the tag."),
    ("onMenu", "() => void", "Adds a menu button (a small chevron) after the name; the screen opens its Menu under it. On a pressable chip the menu is also Shift+F10 or the menu key on the press."),
    ("menuLabel", "string", "Names the menu button, such as `More for 申鶴`. Default `More`."),
    ("menuOpen", "boolean", "The menu is open: `aria-expanded` on the button."),
    ("truncate", "boolean", "Cut the name with an ellipsis to the width the chip is given, as on a tile's tags; give the full name as `title`."),
    ("children", "ReactNode", "The tag name."),
], """col(row(h(A.Chip,null,'portrait'),h(A.Chip,{onRemove:function(){}},'aemeath'),h(A.Chip,{variant:'filter'},'Filter on'),h(A.Chip,{variant:'excluded'},'Excluded'),h(A.Chip,{variant:'filter',swatch:'#b3402a',removable:true},'#b3402a'),h(A.Chip,{variant:'excluded',swatch:'#2f6f8f',removable:true},'#2f6f8f')),row(h(A.Chip,{variant:'suggested',confidence:92},'long hair'),h(A.Chip,{variant:'suggested',confidence:41,muted:true},'outdoors')),row(h(A.Chip,{variant:'suggested',confidence:90,onClick:function(){},onRemove:function(){},removeLabel:'Reject hatsune miku'},'hatsune miku'),h(A.Chip,{variant:'suggested',confidence:50,muted:true,onClick:function(){},onRemove:function(){},removeLabel:'Reject twintails'},'twintails'),h(A.Chip,{variant:'suggested',confidence:88,onClick:function(){},pressIcon:'check',pressLabel:'Confirm long hair',onRemove:function(){},removeLabel:'Reject long hair'},'long hair'),h(A.Chip,{count:'3 of 7',onClick:function(){},pressIcon:'plus',pressLabel:'Put armor on all 7'},'armor')),row(h(A.Chip,{kind:'artist'},'xyz'),h(A.Chip,{kind:'person',variant:'suggested',confidence:72},'mira cos'),h(A.Chip,{title:'Answered in Review',onMenu:function(){},menuLabel:'More for 申鶴'},'申鶴'),h(A.Chip,{warning:true,warningLabel:'Named as an artist on 34 files',title:'Made before 30 Nov 2026',onMenu:function(){},menuLabel:'More for xyz',onRemove:function(){},removeLabel:'Remove xyz'},'xyz')),h('div',{style:{width:120}},h(A.Chip,{truncate:true,title:'Jean (Genshin Impact)'},'Jean (Genshin Impact)')))""",
    None, None)
add("RelationList", "Content", 320, [
    ("title", "string", "The relation, as a label: `Drawn by`, `Cosplayed by`, `Appears with`."),
    ("items", "{name, count?, detail?, picture?, action?, decline?}[]", "The related tags, the most files first; `count` is the files they share as text the screen formatted, `detail` an optional word in `mute` such as a kind. `picture` (`{src?, place?, tone?}`) puts a 40px FaceCutout before the name, a face of the picture (board 147): the row grows to it, the name in 500 with `detail` under it as a note. `place` is where the picture goes in the frame so the face fills it; `tone` is the placeholder's colour for mockups. `action` is the label of one small Button at the row's end, such as `Confirm`; `decline`, a second one after it, its no, such as `Not Kei Arima` (board 213): yes and no side by side, never no alone."),
    ("onDecline", "(index: number) => void", "A press on a row's `decline` button."),
    ("onOpen", "(index: number) => void", "A row is a button: it opens the files with both tags; a face's row opens its menu. Leave out where nothing opens (Review's `Shows`): the rows are words, not presses, with no hover ground and no hand cursor (`is-static`)."),
    ("onAction", "(index: number) => void", "A press on a row's `action` button."),
    ("active", "number", "The row drawn as under the pointer, `raised`: the face whose box on the picture the pointer or the focus is on."),
    ("onActive", "(index: number | null) => void", "The pointer or the focus came onto a row, or left the rows (`null`): the screen draws that face's FaceBox `active`."),
    ("moreLabel", "string", "The last line when there are more than the rows shown, such as `and 14 more`."),
    ("onMore", "() => void", "Shows the rest."),
    ("empty", "string", "Shown when there are no rows, such as `No artist on its files yet`."),
], """h('div',{style:{display:'flex',gap:24,flexWrap:'wrap'}},h('div',{style:{width:260}},h(A.RelationList,{title:'Drawn by',onOpen:function(){},items:[{name:'xyz',count:'34'},{name:'abc',count:'12'},{name:'def',count:'9'},{name:'mori_k',count:'7'},{name:'tsubasa',count:'5'}],moreLabel:'and 14 more'})),h('div',{style:{width:260}},h(A.RelationList,{title:'Cosplayed by',onOpen:function(){},items:[{name:'mira cos',count:'6',detail:'person'}]})),h('div',{style:{width:260}},h(A.RelationList,{title:'Shows (nothing opens: words)',items:[{name:'Mira Hoshi',count:'41',detail:'character'},{name:'sketch',count:'17',detail:'general'}]})),h('div',{style:{width:260}},h(A.RelationList,{title:'Appears with',items:[],empty:'No other character on its files yet'})),h('div',{style:{width:320}},h(A.RelationList,{title:'Faces',active:0,onOpen:function(){},items:[{name:'Mira Hoshi',detail:'You said so',picture:{tone:'var(--thumb-warm)'},action:'Change'},{name:'Kei Arima?',detail:'Suggested by face, 84%',picture:{tone:'var(--thumb-cool)'},action:'Confirm'},{name:'No one you named',picture:{tone:'var(--thumb-warm)'},action:'This is\u2026'}]})))""",
    "What a tag goes with on the files, worked out from the confirmed tags: a relation's label, then a row per related tag with the files they share.",
    ["The label in the `label` type and `mute`, like a level 3 Heading without a fold.",
     "A row is a 28px button: the name, an optional word in `mute`, and the count in mono `mute` at the right; `raised` on hover. It opens the files that have both tags.",
     "A list with nothing to open (no `onOpen`, as Review's `Shows` of a new name) draws its rows as words, not presses: the same 28px row, no hover ground, no hand cursor, out of the tab order (`is-static`). Never a press that does nothing.",
     "The most files first; the screen shows five and puts the rest behind the last line, a plain button such as `and 14 more`.",
     "Never an other name and never a stored link: the rows say what the files show, and change with them. A stored relation (a character's series) is shown with Chips, not here.",
     "With no rows, one line in `mute` says so.",
     "Rows with a `picture` are the faces of a picture in the viewer's panel (board 147): a 40px FaceCutout, the name in 500, the note under it in `mute`, one small Button at the end (`action`). The whole row is `raised` under the pointer and when `active`; `onActive` tells the screen which face's FaceBox to draw strong. The same list, never a row drawn by a view.",
     "The words are the screen's: the list writes no text of its own."])


add("Tabs", "Navigation", 130, [
    ("items", "(string | {value, label, icon?, pinned?, hovered?, focused?, over?})[]", "The tabs, left to right. `icon` draws a 12px icon before the label, for a tab whose kind is not the app's own: an extension's tool tab carries the extension's icon (board 197). A plain string is both value and label; give values when two tabs may share a title. `pinned` draws the pin before the name and leaves the close button out; the screen keeps the pinned tabs first (board 148). `hovered` and `focused` draw a tab under the pointer or with the keyboard focus, for a still board. `over` draws the tab as a DropTarget with files held over it (board 23); in the app the drag sets it."),
    ("value", "string", "The value of the active tab. Leave out to let it keep its own state."),
    ("defaultValue", "string", "The tab active at first when `value` is left out; default the first."),
    ("onChange", "(value: string) => void", ""),
    ("onClose", "(value: string) => void", "The close button of a tab, and a middle click on it. Never called for a pinned tab."),
    ("closeLabel", "string | ((label: string) => string)", "Names a tab's close button by the tab: a function of its label (`Close Refs`), or one text with `{name}` in it. Default `Close {name}`."),
    ("onNew", "() => void", "The plus button at the end."),
    ("newLabel", "string", "Names the plus button. Default `New tab`."),
    ("onMenu", "(value: string, at: {x, y}) => void", "A right click on a tab, or the menu key or Shift+F10 on the focused one, asks for its menu at `at`, the pointer or the tab's middle; the screen draws the Menu there (board 148)."),
    ("pinnedLabel", "string | ((label: string) => string)", "Names a pinned tab for a screen reader: a function of its label (`Refs, pinned`), or one text with `{name}` in it. Default `{name}, pinned`."),
    ("fit", "'wrap' | 'shrink'", "Past the width of the strip: `wrap` (default) puts the tabs on a second line; `shrink` narrows them to `tab-min` (each at most `tab-max`), cuts their labels with an ellipsis and the full label as the tooltip, then scrolls the strip; the plus button never shrinks. The window's strip is `shrink` (ADR 0022)."),
    ("aria-label", "string", "What the tabs are."),
], """col(h('div',{style:{padding:'8px 8px 0',borderRadius:'8px 8px 0 0',background:'var(--bg)'}},h(A.Tabs,{items:[{value:'characters',label:'characters'},{value:'environments',label:'environments'},{value:'poses',label:'poses',hovered:true},{value:'review',label:'Review',focused:true},{value:'queue',label:'Queue'}],defaultValue:'environments'})),h('div',{style:{padding:'8px 8px 0',borderRadius:'8px 8px 0 0',background:'var(--bg)'}},h(A.Tabs,{items:[{value:'refs',label:'Refs',pinned:true},{value:'review',label:'Review',pinned:true},{value:'environments',label:'environments'},{value:'poses',label:'poses'}],defaultValue:'refs'})),h('div',{style:{width:420,padding:'8px 8px 0',borderRadius:'8px 8px 0 0',background:'var(--bg)'}},h(A.Tabs,{fit:'shrink',items:['characters','environments (all of them)','poses for the knight','Review','Queue'],defaultValue:'Review'})))""")

add("SidebarRow", "Navigation", 170, [
    ("label", "string", ""),
    ("icon", "IconName", "Left of the label; dropped on nested rows."),
    ("count", "string", "Shown right in `count` type, as text the screen formatted (`2,104`)."),
    ("current", "boolean", "The place the user is in: `aria-current=\"page\"`."),
    ("pressed", "boolean", "Makes the row a toggle, such as a tag or a medium that filters the view: `aria-pressed`, drawn as `current` while `true`. Leave out for a place."),
    ("level", "number", "Depth in the folder tree: 0, 1, 2. Each level indents 16px."),
    ("alert", "boolean", "Show the count as something that needs attention."),
    ("note", "string", "Short word at the right, such as `offline`; when the row is too narrow, it and the label are both cut short."),
    ("detail", "string", "A second line under the label in `mute`, 12px, such as when a source was read or how it stands (board 223); it wraps rather than being cut, so the label keeps the row's width. The row grows to fit, its icon beside the label. Use it in place of `note` where the word could be long."),
    ("muted", "boolean", "For a place that cannot be opened now."),
    ("title", "string", "Tooltip, such as the full path."),
    ("tint", "'cool' | 'warm'", "Colour of the icon, for a pin the owner coloured: `thumb-cool` or `thumb-warm`. Default the text colour; a muted row stays `mute`."),
    ("onClick", "() => void", ""),
    ("onContextMenu", "(event: MouseEvent) => void", "A right click, such as for the menu of a tag."),
    ("lead", "ReactNode", "Drawn in place of the icon, such as a person's face (a 20px round FaceCutout) on a tag recognised by face (board 146)."),
    ("press", "{class, describedBy?, onKeyDown?, onMouseDown?, onAuxClick?, onDoubleClick?, tabIndex?, key?}", "What a list that holds the row adds to its press: its own class, a description, its keys and the middle button. ReorderList's rows are SidebarRows through it (board 167): its keys to move a row and its drag, never a copy of the row. The Chooser's rows also take `tabIndex` (one Tab stop among them), `onDoubleClick` (a folder opens, a file is chosen) and `key` (as `data-key`) through it (board 205)."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:2,maxWidth:300}},h(A.SidebarRow,{lead:h(A.FaceCutout,{size:20,shape:'round',tone:'var(--thumb-warm)'}),label:'Mira Hoshi',count:'38'}),h(A.SidebarRow,{icon:'star',tint:'warm',label:'Poses to study'}),h(A.SidebarRow,{icon:'folder',label:'characters',count:'2,104'}),h(A.SidebarRow,{icon:'folder',label:'environments',count:'640',hovered:true}),h(A.SidebarRow,{icon:'image',label:'All images',count:'12,480',current:true}),h(A.SidebarRow,{label:'sketches',count:'88',level:1}),h(A.SidebarRow,{icon:'tag',label:'Review',count:'12',alert:true}),h(A.SidebarRow,{icon:'cloud',label:'smidja-explorer-extensions',detail:'Read 11:30'}),h(A.SidebarRow,{icon:'cloud',label:'smidja marketplace',detail:'Not open yet',muted:true}))""")

add("Menu", "Navigation", 270, [
    ("items", "(string | {label, value?, hint?, reason?, danger?, disabled?, active?, checked?, toggle?, swatch?, picture?, title?, items?, open?} | '-')[]", "`'-'` is a divider. Put destructive items last. `active` highlights the command Enter would run (Open). `checked` makes the item one choice among values, `menuitemradio` with `aria-checked`, the current one (`true`) highlighted; with `toggle` it is an on/off setting, `menuitemcheckbox`. An item with `items` opens a submenu of them; `open` draws its submenu open, for a still board. `swatch`, a colour as `#rrggbb`, draws the item as a 20px Swatch with the label as its code: a colour offered for the search (board 78). `picture`, `{src?, place?, turn?, icon?}`, draws a round 20px FaceCutout before the label: a tag's picture, its face or its kind's icon in the tag field's list (board 230). Menus of commands have none. The label is always text. `title` is the item's tooltip: a tag's description's first sentence in the tag field's list, so two tags of one name tell apart (board 111). `reason` says why a `disabled` item is greyed (\"Switched off in Settings\", \"Pick 2 to 4 files\"), in `mute` body text at the right in place of the key hint; a reason is never drawn as a key (boards 129, 220)."),
    ("onSelect", "(value: string) => void", "Gets the `value` of the item, or its label when it has none."),
    ("onClose", "() => void", "Called on Escape, and on Tab, which leaves the menu as Escape does (not in a submenu)."),
    ("autoFocus", "boolean", "Move keyboard focus into the menu when it appears."),
    ("aria-label", "string", "What the menu is for."),
], """h('div',{style:{display:'flex',alignItems:'flex-start',gap:264}},h(A.Menu,{items:[{label:'Open',hint:'Enter',active:true},{label:'Rename',hint:'F2'},{label:'Find similar',hint:'Ctrl M'},{label:'Add to a collection',open:true,items:[{label:'Coat project',hint:'64',active:true},{label:'Armor sheets',hint:'212'},'-','New collection…']},{label:'Paste',hint:'Ctrl V',disabled:true},{label:'Compare the picked',reason:'Pick 2 to 4 files',disabled:true},'-',{label:'Move to the recycle bin',hint:'Del',danger:true}]}),h('div',{style:{display:'flex',flexDirection:'column',gap:16}},h(A.Menu,{'aria-label':'Colours for the search',items:[{label:'#b3402a',swatch:'#b3402a',hint:'Recent'},{label:'#b34a3c',swatch:'#b34a3c',hint:'Recent'},'-',{label:'Pick a colour…',active:true}]}),h(A.Menu,{'aria-label':'Tags found',items:[{label:'horse',hint:'19',picture:{tone:'var(--thumb-warm)'},active:true},{label:'horse armour',hint:'4',picture:{tone:'var(--thumb-cool)'}},{label:'horse racing',hint:'2',picture:{icon:'tag'}}]})))""")

add("GridTile", "Content", 800, [
    ("src", "string", "The thumbnail. Without one the tile is a flat placeholder."),
    ("alt", "string", ""),
    ("state", "'default' | 'hover' | 'selected' | 'focus' | 'loading' | 'error' | 'cut' | 'gone'", "`cut`: on the clipboard, waiting for paste. `gone`: the file or folder is no longer there or cannot be reached: in the recycle bin, not found, its drive not connected."),
    ("ratio", "string", "CSS aspect ratio of the image. Default `3 / 4`."),
    ("badge", "string", "Format badge, bottom left: GIF, a video length, a page count."),
    ("tags", "ReactNode", "The file's tags as small Chips on the foot of the picture, beside the badge (board 154): one line, the space of the corner's two controls kept free at its right, those that do not fit left out and named in the line's tooltip by the screen. They take no room under the tile, so a grid's rows are as close with tags as without."),
    ("medium", "string", "The medium's group as a MediumBadge, top right: `Photo`, `Art`, `AI-generated`, `Screenshot`."),
    ("mediumState", "'confirmed' | 'suggested'", "Filled when confirmed, dashed when only suggested."),
    ("mediumStateLabel", "string", "The state in words, for the badge's tooltip."),
    ("mediumTitle", "string", "The badge's tooltip in full, such as `Art: sketch, suggested`; default the medium and the state."),
    ("label", "string | ReactNode", "Caption under the tile; off in the default grid. A Marked marks the words a search matched."),
    ("tone", "string", "Placeholder colour for mockups."),
    ("height", "number", "Fixed height in px, for justified rows; replaces `ratio`."),
    ("kind", "string", "For a file that is not an image: its type, shown in place of a picture."),
    ("icon", "string", "For a file that is not an image: the system's icon of its type, centred above the type."),
    ("onIconError", "() => void", "The icon did not load; the tile keeps the type alone."),
    ("name", "string", "File name under the tile, in `text` colour."),
    ("reason", "string", "For `error`: why; default `No preview`. For `gone`: where it went, in a few words at the top left, such as `In the recycle bin` or `Not connected`; none when left out."),
    ("title", "string", "Tooltip, such as the full name."),
    ("onDblClick", "() => void", "Opens the file."),
    ("onPictureError", "() => void", "The picture did not load."),
    ("children", "ReactNode", "Overlay inside the image box."),
    ("corner", "ReactNode", "One control in the bottom-right corner of the image box, such as the favourites heart: a small plain icon Button with `pressed`. Shown while the pointer is over the tile or the focus is in it; presses, clicks, double clicks and Enter or Space on it stay in it, so they neither select nor open the file."),
    ("cornerShown", "boolean", "Keep the corner control shown without the pointer, such as the filled heart of a favourite."),
    ("action", "ReactNode", "The tile's own action, left of the corner control in the same corner: Find similar, the smallest plain icon Button with the `find-similar` icon. Shown only while the pointer is over the tile or the focus is in it, never by `cornerShown`; its presses stay in it, as the corner's do."),
    ("suggested", "boolean", "Only suggested, not yet the owner's: a sequence's offered step (board 117). A 1px dashed `mute` edge inside the picture, as a suggested Chip or MediumBadge is dashed."),
    ("stack", "ReactNode", "A group folded into this tile (board 128): the tile drawn as a stack, and this control at its top left, the smallest Button with the count that opens the group. Its presses stay in it."),
    ("turn", "0 | 90 | 180 | 270", "The owner's turn of the picture (ADR 0042), in degrees clockwise: the thumbnail is drawn turned, a quarter turn fitted to the tile's box; the thumbnail itself is not made again."),
    ("animation", "string", "For an animated file (ADR 0068, board 150): the animated preview. It is fetched and drawn over the still only while the tile plays: 300 ms after the pointer came over it, or by `playing`. One tile plays at a time, the one under the pointer first; leaving it brings the still back. Leave it out to keep the tile still, as with reduced motion or the setting off; the `badge` says the file is animated either way."),
    ("playing", "boolean", "Play without the pointer, while it is over no other animated tile: the cursor's tile."),
    ("onAnimationError", "() => void", "The animation did not load; the tile keeps its still."),
    ("tick", "{checked, label, onTick?, onChange?}", "A tick at the top left of the picture, a Checkbox `onPicture` named by `label` (the file's name), as Review's, Tag match's and a sequence's tiles have it (boards 109, 134, 167): a click on it comes to `onTick` before the tile's own, and the screen keeps the tile's click from following. One tile with a tick, never a second component (TickTile is gone)."),
], """h('div',{style:{display:'grid',gridTemplateColumns:'repeat(4,minmax(0,1fr))',gap:12,maxWidth:640}},h(A.GridTile,{tone:'var(--thumb-cool)',label:'Ticked, as in Review',tick:{checked:true,label:'pose-014.png'}}),h(A.GridTile,{tone:'var(--thumb-warm)',state:'focus',label:'Not ticked, at the cursor',tick:{checked:false,label:'pose-015.png'}}),h(A.GridTile,{tone:'var(--thumb-warm)',badge:'GIF',label:'Animated: plays under the pointer',animation:'data:image/gif;base64,R0lGODlhBgAIAIEAAMm+qgAAAAAAAAAAACH/C05FVFNDQVBFMi4wAwEAAAAh+QQAKAAAACwAAAAABgAIAAAIDgABCBxIsKDBgwgTDgwIACH5BAEoAAEALAAAAAAGAAgAgbC6xAAAAAAAAAAAAAgOAAEIHEiwoMGDCBMODAgAIfkEASgAAQAsAAAAAAYACACB1qqMAAAAAAAAAAAACA4AAQgcSLCgwYMIEw4MCAAh+QQBKAABACwAAAAABgAIAIGgsJYAAAAAAAAAAAAIDgABCBxIsKDBgwgTDgwIADs='}),h(A.GridTile,{tone:'var(--thumb-cool)',badge:'WEBP',label:'Animated, at the cursor: plays',state:'focus',playing:true,animation:'data:image/gif;base64,R0lGODlhBgAIAIEAAMm+qgAAAAAAAAAAACH/C05FVFNDQVBFMi4wAwEAAAAh+QQAKAAAACwAAAAABgAIAAAIDgABCBxIsKDBgwgTDgwIACH5BAEoAAEALAAAAAAGAAgAgbC6xAAAAAAAAAAAAAgOAAEIHEiwoMGDCBMODAgAIfkEASgAAQAsAAAAAAYACACB1qqMAAAAAAAAAAAACA4AAQgcSLCgwYMIEw4MCAAh+QQBKAABACwAAAAABgAIAIGgsJYAAAAAAAAAAAAIDgABCBxIsKDBgwgTDgwIADs='}),h(A.GridTile,{tone:'var(--thumb-cool)',label:'Heart, hidden',corner:h(A.Button,{variant:'plain',size:'xs',icon:'heart',iconOnly:true,pressed:false,'aria-label':'Favourite'})}),h(A.GridTile,{state:'hover',tone:'var(--thumb-warm)',label:'Heart under the pointer',corner:h(A.Button,{variant:'plain',size:'xs',icon:'heart',iconOnly:true,pressed:false,'aria-label':'Favourite'})}),h(A.GridTile,{tone:'var(--thumb-cool)',label:'A favourite',cornerShown:true,corner:h(A.Button,{variant:'plain',size:'xs',icon:'heart-filled',iconOnly:true,pressed:true,'aria-label':'Favourite'})}),h(A.GridTile,{state:'hover',tone:'var(--thumb-cool)',label:'Find similar beside the heart',action:h(A.Button,{variant:'plain',size:'xs',icon:'find-similar',iconOnly:true,'aria-label':'Find similar'}),corner:h(A.Button,{variant:'plain',size:'xs',icon:'heart',iconOnly:true,pressed:false,'aria-label':'Favourite'})}),h(A.GridTile,{tone:'var(--thumb-warm)',label:'A favourite at rest: the heart alone',cornerShown:true,action:h(A.Button,{variant:'plain',size:'xs',icon:'find-similar',iconOnly:true,'aria-label':'Find similar'}),corner:h(A.Button,{variant:'plain',size:'xs',icon:'heart-filled',iconOnly:true,pressed:true,'aria-label':'Favourite'})}),h(A.GridTile,{label:'Default'}),h(A.GridTile,{state:'hover',tone:'var(--thumb-warm)',label:'Under the pointer'}),h(A.GridTile,{state:'selected',label:'Selected'}),h(A.GridTile,{state:'focus',tone:'var(--thumb-warm)',label:'Keyboard focus'}),h(A.GridTile,{state:'loading',label:'Loading'}),h(A.GridTile,{state:'error',label:'Cannot be read'}),h(A.GridTile,{state:'cut',tone:'var(--thumb-warm)',label:'Cut, waiting for paste'}),h(A.GridTile,{state:'gone',tone:'var(--thumb-warm)',reason:'In the recycle bin',label:'Gone'}),h(A.GridTile,{state:'gone',tone:'var(--thumb-cool)',label:'Gone, no words: a smaller tile'}),h(A.GridTile,{badge:'GIF',label:'With a badge'}),h(A.GridTile,{kind:'PDF',ratio:'4 / 3',name:'brief.pdf'}),h(A.GridTile,{tone:'var(--thumb-cool)',turn:90,label:'Turned a quarter'}),h(A.GridTile,{tone:'var(--thumb-warm)',label:'Only suggested',suggested:true}),h(A.GridTile,{tone:'var(--thumb-cool)',label:'A sequence as one tile',badge:'1 / 5',stack:h(A.Button,{variant:'plain',size:'xs',icon:'film','aria-label':'Open the 5 steps as film'},'5')}))""")

add("ListRow", "Content", 380, [
    ("cells", "(string | {text, mono?, tone?, align?, lines?, onClick?, pressLabel?, sort?})[]", "First cell is the name; in a body row `onClick` makes the cell's words a press of their own, such as a count that opens Review on that tag (the tag manager), named by `pressLabel`, its digits where the column's others are; `text` is a string or a node, such as a Marked for the words a search matched; `mono` sets numbers in `count` type; `tone` (`ok`, `warn`, `danger`) colours a cell that says a result in words; `align: 'end'` sets a number at the right edge of its column; `lines: 2`, in a row of two lines, lets the cell's words run onto the second line, cut with an ellipsis after it (a description, a note). In the header, `onClick` makes the cell a button that sorts the table, and `sort` (`ascending` or `descending`) marks the column the table is ordered by: the strong weight and an arrow, up for ascending, down for descending, before the words in a column set at the end."),
    ("columns", "string", "CSS grid columns shared by every row of the table."),
    ("header", "boolean", "The header row."),
    ("selected", "boolean", ""),
    ("muted", "boolean", "For files the library does not manage."),
    ("tone", "'warn' | 'danger'", "A row that must stand out, such as a failed or unfinished entry of a log: a 3px bar at the left in the tone. Its words still say why."),
    ("wrap", "boolean", "Cells whose words are sentences wrap onto more lines and the row grows, its cells set at the top (the look-alikes' comparison). Default: one line, cut with an ellipsis."),
    ("lines", "1 | 2", "`2`: a row of two lines, `row-tall` high (56px) and the same for every row, so a virtual Table can hold it: a cell with `lines: 2` (a description) runs onto the second line and is cut with an ellipsis after it, a picture two `thumb-xs` tall (48px) fits beside the name, and the other cells keep one line, centred. The two-line cell takes the row's colour, `text`, or `mute` in a muted row. The chosen row says so by its fill and bar alone: the name keeps its weight. Descriptions' lines and the groups of Duplicates. Not on the header. Default `1`."),
    ("grid", "boolean", "The row is in a grid: in a Table that chooses or opens rows (`role=\"grid\"`) and in the browser's Details view, its cells are `gridcell`s, else `cell`s. Table sets it on its own rows. No change to the look."),
    ("drop", "{over, onDragEnter?, onDragOver?, onDragLeave?, onDrop?}", "Makes a body row a DropTarget (edge inside), with DropTarget's props: the dashed outline while `over`. The tag manager's rows take files dropped on a tag this way (board 104)."),
], """h('div',{style:{maxWidth:560}},h(A.ListRow,{header:true,cells:[{text:'Name',sort:'ascending',onClick:function(){}},{text:'Size',align:'end',onClick:function(){}},{text:'Changed',onClick:function(){}}]}),h(A.ListRow,{cells:['forest_path_02.png',{text:'3.1 MB',mono:true,align:'end'},'Today']}),h(A.ListRow,{selected:true,cells:['aemeath_fullbody_03.jpg',{text:'2.4 MB',mono:true,align:'end'},'Today']}),h(A.ListRow,{muted:true,cells:['notes.txt',{text:'2 KB',mono:true,align:'end'},'12 Oct 2026']}),h(A.ListRow,{tone:'danger',cells:['scan_0412.psd',{text:'Failed',tone:'danger'},'Today']}),h(A.ListRow,{cells:['hatsune miku',{text:'38',mono:true,align:'end',onClick:function(){},pressLabel:'Review 38 suggestions of hatsune miku'},'Character']}),h(A.ListRow,{wrap:true,columns:'120px minmax(0,1fr) minmax(0,1fr)',cells:['Colours','Both mostly teal and grey, the same three hues in the same order','One warm accent the other lacks']}),h(A.ListRow,{lines:2,columns:'48px minmax(0,1fr) minmax(0,2fr) 64px',cells:[{text:h('span',{style:{display:'block',width:48,height:48,borderRadius:4,background:'var(--thumb-warm)'}})},'dusk_knight.jpg',{lines:2,text:'A knight in golden armour stands on a ridge at dusk, the low sun behind him catching the edges of the plates and the banner he holds'},{text:'Today',mono:true,align:'end'}]}),h(A.ListRow,{lines:2,selected:true,columns:'48px minmax(0,1fr) minmax(0,2fr) 64px',cells:[{text:h('span',{style:{display:'block',width:48,height:48,borderRadius:4,background:'var(--thumb-cool)'}})},'forest_path_02.png',{lines:2,text:'A narrow path through a pine forest in fog'},{text:'Today',mono:true,align:'end'}]}),h(A.ListRow,{lines:2,muted:true,columns:'48px minmax(0,1fr) minmax(0,2fr) 64px',cells:[{text:h('span',{style:{display:'block',width:48,height:48,borderRadius:4,background:'var(--thumb-warm)'}})},'plates_ref.webp',{lines:2,text:'Earlier: close study of overlapping armour plates, brass rivets along each edge'},{text:'Oct 12',mono:true,align:'end'}]}))""")

add("Marked", "Content", 130, [
    ("text", "string", "The line of text, shown as it is."),
    ("marks", "{start, end}[]", "The ranges to mark, as offsets into `text` (from `start` up to but not including `end`). Ranges that overlap or touch are joined; out of range they are cut to the text; empty ones are dropped."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:12,maxWidth:420}},h(A.Marked,{text:'Title: Golden armor at dusk',marks:[{start:7,end:13},{start:14,end:19}]}),h('div',{style:{width:180}},h(A.GridTile,{tone:'var(--thumb-warm)',ratio:'4 / 3',name:'dusk_knight.jpg',label:h(A.Marked,{text:'Title: Golden armor at dusk',marks:[{start:7,end:13},{start:14,end:19}]})})),h(A.ListRow,{columns:'minmax(0, 1.2fr) 80px minmax(0, 1.6fr)',cells:['plates_ref.webp','Note',{text:h(A.Marked,{text:'... the gold armor plates for ...',marks:[{start:13,end:18}]})}]}))""",
    "A line of text with the words a search matched marked: a tile's caption, a cell of the details view.",
    ["The marked words sit on a `mark` fill with 2px corners and take the `text` colour; the rest keeps the colour of where it sits.",
     "Pass it where a GridTile takes its `label` or a ListRow cell its `text`.",
     "It takes text and ranges, never markup: the text is shown as it is, so nothing in it can become HTML.",
     "Ranges are offsets into the text as the script counts them. Overlapping ranges are joined; ranges out of the text are cut to it; empty ones are dropped."])

add("Table", "Content", 520, [
    ("columns", "{key, label, width?, align?, mono?, sortable?, first?}[]", "The columns, in order. `width` is a CSS grid track (`120px`, `minmax(0, 2fr)`); without it the first column takes `minmax(0, 2fr)` and the others `minmax(0, 1fr)`. `align: 'end'` with `mono` for a number: at the right, in `count` type, its header at the right too. `sortable` makes the header a button; `first` is the order its first press gives: `ascending` for names and dates, `descending` for counts and sizes. Default `ascending`."),
    ("rows", "{key, cells, selected?, muted?, tone?, group?}[]", "The rows. `cells` as ListRow takes them, one per column; `key` names the row for `chosen`, `onChoose` and `onOpen`. `selected` marks a row picked beside the one chosen, as Ctrl and a click pick. `muted`, `tone` and `drop` as ListRow. `group` (`{key, title, count?, note?}`) puts a level 4 Heading with its count or its note before the first row of each run of rows with one group; it stays on top while its rows scroll, and the keys move across the groups."),
    ("sort", "{key, dir}", "The column the rows are in the order of, and which way (`ascending` or `descending`): its header in the strong weight with the arrow, and `aria-sort` on it. The table never sorts rows itself: the screen does, in Go or in its state."),
    ("onSort", "(key, dir) => void", "A press on a sortable header: the first press on a column gives its `first`, a press on the column already sorted turns it."),
    ("chosen", "string | number", "The key of the row chosen: the `chip` fill and the `accent` bar, and the row in the tab order. Leave out, with `defaultChosen`, for a table that keeps its own."),
    ("defaultChosen", "string | number", ""),
    ("onChoose", "(key, extend, how) => void", "A click, Space, or Up, Down, Page Up, Page Down, Home and End in the rows. `extend` is true for Ctrl and a click or Ctrl+Space: the screen picks the row beside the others, or unpicks it when it was picked. `how` is `press` for a click and `key` for the keys, so a screen that opens a row on a click does not open each row the arrow keys pass."),
    ("onPick", "(keys) => void", "A table that picks several (board 108): Shift and a click, or Shift with Up, Down, Page Up, Page Down, Home and End, hands over the rows from the row chosen to that one; Ctrl+A every row. The screen picks them in place of those picked before; the choice stays where it was. Without it Shift moves and chooses as without, and Ctrl+A is the window's."),
    ("onClear", "() => boolean", "Escape in the rows of a table that picks several: the screen unpicks every row, the choice staying, and says whether anything was picked; when it was, the key goes no further (a tab is not closed by it)."),
    ("onOpen", "(key) => void", "A double click or Enter on a row."),
    ("onContextMenu", "(key, event) => void", "A right click on a row, or the menu key or Shift+F10 on the focused row: the screen opens the row's Menu at the pointer or under the row. Was `onMenu`: `onMenu` is a menu button's, as Chip's."),
    ("empty", "{title, body?, action?}", "What the table shows with no rows, under its header: a plain EmptyState. Say what is the case and what to do; for a find that matched nothing, the action clears it."),
    ("onEmptyAction", "() => void", ""),
    ("sticky", "boolean", "The header stays on top while the rows scroll: in the table's own box (`maxHeight`) or in the panel's."),
    ("maxHeight", "number", "Height in px past which the table scrolls in itself."),
    ("hovered", "string | number", "The key of the row under the pointer, for a still board."),
    ("focused", "string | number", "The key of the row holding the keyboard focus, for a still board."),
    ("focusedColumn", "string", "The key of the header holding the keyboard focus, for a still board."),
    ("virtual", "boolean", "A long list (Batches, the file log, Missing): only the rows that show are drawn, the rest stand as room, with the same rows, keys, roles and sorting. The table fills its box (or `maxHeight`) and scrolls in itself, its header on top; `aria-rowcount` and `aria-rowindex` say where a row is. With `group` each group's heading stays on top of its rows under the header (Batches' months); a board draws a grouped table whole."),
    ("rowHeight", "number", "With `virtual`: the height of every row, default the `row` token (32px). Rows that wrap are not virtual."),
    ("onRange", "(first: number, last: number) => void", "With `virtual`: the rows drawn now changed, from `first` up to, not with, `last`; the screen reads what they need."),
    ("wrap", "boolean", "Rows as ListRow `wrap`: cells that are sentences wrap and the row grows. Not with `virtual`."),
    ("lines", "1 | 2", "Rows as ListRow `lines`: `2` draws every row two lines tall (`row-tall`), the header one line; with `virtual` the rows are `row-tall` high unless `rowHeight` says another. Default `1`."),
    ("loading", "number", "The rows on their way, for a first read slower than the `wait-slow` token (board 110): with no rows, that many flat bars (at most ten) stand in their places in place of the empty state, and the table is `aria-busy`. `0` draws nothing and still holds back the empty state. Leave out once the rows are read."),
    ("aria-label", "string", "Names the table."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:16,maxWidth:640}},h(A.Table,{'aria-label':'Could not be processed, on its way',columns:[{key:'file',label:'File'},{key:'step',label:'Step'},{key:'tries',label:'Tries',width:'64px',align:'end',mono:true}],rows:[],loading:3,empty:{title:'Every file was processed.'}}),h(A.Table,{'aria-label':'All batches',virtual:true,maxHeight:160,chosen:3,columns:[{key:'when',label:'When',sortable:true},{key:'site',label:'Site'},{key:'files',label:'Files',width:'64px',align:'end',mono:true,sortable:true,first:'descending'}],sort:{key:'when',dir:'descending'},rows:Array.from({length:6000},function(_,i){return {key:i,cells:['Batch '+(6000-i),i%3?'pixiv':'danbooru',String(12+i%40)]}})}),h(A.Table,{'aria-label':'Could not be processed',columns:[{key:'file',label:'File',sortable:true},{key:'step',label:'Step',sortable:true},{key:'tries',label:'Tries',width:'64px',align:'end',mono:true,sortable:true,first:'descending'}],sort:{key:'tries',dir:'descending'},chosen:'b',hovered:'c',sticky:true,maxHeight:200,rows:[{key:'a',cells:['scan_0412.psd','Thumbnails',3]},{key:'b',cells:['armor_sheet.tif','Thumbnails',2]},{key:'c',cells:['dusk_knight.jpg','Tags',1]},{key:'d',cells:['clip_0031.mp4','Fingerprints',1]},{key:'e',cells:['notes.heic','Thumbnails',1]},{key:'f',cells:['pose_ref_12.webp','Image similarity',1]}]}),h(A.Table,{columns:[{key:'file',label:'File',sortable:true},{key:'step',label:'Step'},{key:'tries',label:'Tries',width:'64px',align:'end',mono:true}],rows:[],empty:{title:'Every file was processed.'}}))""",
    "One table: a header whose columns sort, rows to choose and open from the keyboard, numbers at the right, an empty state, and a header that stays on top. Its rows are ListRows.",
    ["Every list of rows with columns is a Table: the Queue's lists, the tag manager, Review's names, Duplicates, the file log, Batches, the settings' lists of folders. A view never lays out a header and rows by hand.",
     "A sortable header is a button in the tab order; the column the rows are in is in the strong weight with an arrow (up ascending, down descending) and carries `aria-sort`. A first press sorts names A to Z and counts most first; a second press turns it (board 50). The screen sorts; the table draws.",
     "Numbers (counts, sizes, tries) sit at the right of their column in `count` type, their header too, so the digits line up.",
     "Rows as ListRow: `row` height, `raised` under the pointer, the row chosen `chip` with the 3px `accent` bar. The rows are one stop in the tab order: Tab reaches the focused row (the chosen one, until Ctrl moves the focus away). With `chosen` or `onOpen` the table is a `grid`, its rows carry `aria-selected` and their cells are `gridcell`s (ListRow's `grid`); without, a plain `table` of `cell`s.",
     "Keys, as in Windows Explorer (board 76). Up and Down move the choice and the focus one row; Page Up and Page Down a box of rows (as many as show, less one); Home and End to the first and the last. With Ctrl held the same keys move only the focus: the ring goes to a row, nothing is chosen. Space chooses the focused row alone; Ctrl+Space picks it beside the rows already picked, or unpicks it. Ctrl and a click does the same with the pointer. Enter or a double click opens; the menu key or Shift+F10 opens the focused row's menu, as a right click does.",
     "A table that picks several (`onPick`: Review's new names; the Queue's failed and processed files, board 108) picks as the browse grid does (selection.ts): Shift and a click, or Shift with a movement key, picks the run from the row chosen to that row and nothing else; Ctrl+A picks every row; Esc unpicks them all, leaving the choice. The screen shows a SelectionBar under the table while rows are picked, and the menu of a picked row acts on all of them.",
     "Picked rows look as the chosen row (`chip`, the `accent` bar). The focus is the inset ring (`ring-inset`) on its own, so a focused row that is not picked shows the ring and no fill.",
     "Rows in groups (the tag manager's possible duplicates by why, Review's tags by kind): one header over all, a level 4 Heading with its count before each group's rows, staying on top while they scroll.",
     "With no rows the header stays and a plain EmptyState under it says why; a find that matched nothing offers to clear it.",
     "Never an empty state before the first answer (board 110): while the rows are on their way the screen gives `loading`. A read faster than `wait-slow` (150 ms) shows nothing; past it, flat bars in the rows' places, as many as the screen knows are coming (a count it already has), so nothing under the table moves when they come. A list read again keeps its rows until the new ones replace them.",
     "`sticky` keeps the header on top while the rows scroll, in the panel or in the table's own box (`maxHeight`).",
     "A long list is `virtual` (board 100): the table draws only the rows that show and keeps the room of the others, with the same keys, roles and sorting; a view never builds a long table from a grid of its own. Every row is one `row` tall, or one `row-tall` with `lines: 2` (Descriptions' lines).",
     "A cell may hold what acts on its row: a small plain Button (Remove, Include again) in the last column, a Status, or in a table of settings the row's SegmentedControl. Tab reaches those controls after the row.",
     "The words are the screen's: the table writes no text of its own."])

add("Progress", "Content", 120, [
    ("value", "number", "How far, from 0 to `max`. Leave out when the length is not known: the bar moves to say the work goes on."),
    ("max", "number", "Default 100."),
    ("tone", "'accent' | 'warn'", "`warn` for a paused job."),
    ("label", "string", "What is being done, and how many of how many."),
    ("aria-label", "string", "Names the bar when it has no label."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:14,maxWidth:420}},h(A.Progress,{value:62,max:140,label:'Tagging 62 of 140 images'}),h(A.Progress,{value:70,tone:'warn',label:'Paused while you work'}),h(A.Progress,{label:'Checking links'}))""")

add("Icon", "Content", 260, [
    ("name", "IconName", ", ".join(ICON_NAMES) + "."),
    ("size", "number", "Default 16."),
    ("label", "string", "Only when the icon stands alone and carries meaning."),
], """row.apply(null,""" + JS_NAMES + """.map(function(n){return h('span',{key:n,title:n,style:{display:'inline-flex',alignItems:'center',gap:6,width:150,color:'var(--text)'}},h(A.Icon,{name:n}),h('span',{style:{color:'var(--mute)'}},n));}))""",
    "The stroke icons the interface uses, the icons a pin in the sidebar can take, and the viewer's tools.",
    ["16px, 1.5px stroke, round caps, in the colour of the text beside it.",
     "Decorative by default (hidden from screen readers). Give a `label` only when no text says the same.",
     "The icons a pin can take, in the IconPicker's order: " + ", ".join(PIN_ICONS) + ".",
     "The viewer's tools: rotate-left, rotate-right, flip-horizontal, flip-vertical, zoom-in, zoom-out, full-screen, exit-full-screen.",
     "minimise, maximise and restore are the window's caption buttons, drawn by TitleBar only: a line, a box, and two boxes for a maximised window's Restore, as Windows draws them.",
     "find-similar: a picture with a magnifier, the Find similar button on a tile (GridTile's `action`) and wherever Find similar is an icon.",
     "A tag's kind, beside the tag's name where kinds are mixed (Tags in this view, the tag manager's kinds, Choose tags), one icon per kind and the same everywhere: character mask, series book, person user, artist pencil, subject target, general tag, meta info; a medium takes its group's icon (Photo camera, Art brush, AI-generated sparkle, Screenshot image), as the Medium section shows it, and the kind Medium as a whole (the tag manager's list of kinds) brush. mask, target and info are drawn for the kinds.",
     "pause and play are the two faces of a pause toggle (a JobCard's own Pause and Resume): two bars, and a right-pointing triangle on the same 3.5 to 12.5 height, starting where the pause's first bar is.",
     "One icon is filled: heart-filled, the heart of a pressed toggle (a picture in favourites). It is the heart's outline, filled in the same colour.",
     "Need an icon that is not here? Draw it on the same 16px grid with the same stroke; never use emoji or a filled set."])

add("Banner", "Feedback", 180, [
    ("tone", "'info' | 'warn' | 'danger'", "Default `info`."),
    ("action", "string", "Label of the one button."),
    ("title", "string", "Optional bold lead-in."),
    ("primary", "boolean", "Make the button primary, when it is the one thing to do."),
    ("onAction", "() => void", ""),
    ("actionState", "{ disabled?: boolean; reason?: string; busy?: boolean }", "The button disabled, with its reason (Button `reason`), or busy while its press is under way (Button `busy`), as an extension's action item asks (board 198)."),
    ("onClose", "() => void", "Adds a close button (a plain `xs` cross) at the right end, for a banner that only informs and may be put away, such as Not in the library on a folder the owner keeps outside it (board 168). Drawn only on the `info` tone: a warning or a failure has none, and neither has a banner that waits for an answer. The screen remembers it was closed where that matters. A board passes a function that does nothing."),
    ("closeLabel", "string", "Names the close button and is its tooltip, such as `Hide for this folder`. Pass it with `onClose`."),
    ("children", "ReactNode", "What happened and what still works."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:8,maxWidth:520}},h(A.Banner,{action:'Add it'},'This folder is not in the library yet.'),h(A.Banner,{action:'Add to the library',onClose:function(){},closeLabel:'Hide for this folder'},'Downloads is not in the library.'),h(A.Banner,{tone:'warn',action:'Look again'},'The drive D: is not connected. Thumbnails still show.'),h(A.Banner,{tone:'danger',action:'Show them'},'3 files could not be moved.'))""")

add("Dialog", "Feedback", 380, [
    ("title", "string", "The question."),
    ("children", "ReactNode", "One line on what is kept or lost."),
    ("confirm", "string", "Label of the primary button, named after what it does."),
    ("confirmDisabled", "boolean", "Greys the primary button while what it does cannot be done yet, such as while a question waits for an answer."),
    ("confirmReason", "string", "Why the primary button is greyed, in words: its tooltip and description (Button `reason`), as Tag 212 files waits for the subfolder names (board 219)."),
    ("confirmBusy", "boolean", "The primary button's press is under way (Button `busy`): an extension's dialog waiting for its reply (board 198)."),
    ("cancel", "string | 'none'", "Default `Cancel`; `none` hides it."),
    ("onConfirm", "() => void", ""),
    ("onCancel", "() => void", ""),
    ("onClose", "() => void", "Called on Escape."),
    ("from", "string", "A dialog an extension opened: `From Source lookup` at the start of the foot, in `mute`."),
    ("help", "string", "The way into the guide, `Learn more`: a plain xs Button with the help icon at the start of the foot (board 138), for a dialog that asks something the owner may not know, such as a model's first download."),
    ("onHelp", "() => void", ""),
    ("secondary", "string", "A quiet Button at the very start of the foot, before `from` and `help`, for a choice beside the question's own that is neither Cancel nor the action: Clear in the chooser of an optional field that holds a value (board 205). One at most; never a second primary."),
    ("onSecondary", "() => void", ""),
    ("width", "number", "Width in px, past 440px: for a dialog that holds a reference rather than a question, such as the keyboard help, its body in `text`; and for a form of several groups, such as the folder import (board 116), at `measure` (820px), its groups in two columns of at least `column-md` that stack under `narrow`."),
], """col(h(A.Dialog,{title:'Move 128 files to the recycle bin?',confirm:'Move 128 files'},'Their tags and notes are kept for 30 days in case you restore them.'),h(A.Dialog,{title:'Choose a folder',width:560,secondary:'Clear',from:'For Rule engine',confirm:'Choose'},'D:\\\\Refs\\\\Anatomy'))""")

add("EmptyState", "Feedback", 160, [
    ("title", "string", "What is the case."),
    ("children", "ReactNode", "What to do about it."),
    ("action", "string", "Label of the one button."),
    ("icon", "IconName", "Optional icon above the title."),
    ("plain", "boolean", "No fill, when it already sits on a panel."),
    ("onAction", "() => void", ""),
    ("actionState", "{ disabled?: boolean; reason?: string; busy?: boolean }", "The button disabled, with its reason (Button `reason`), or busy while its press is under way (Button `busy`), as an extension's action item asks (board 198)."),
], """h(A.EmptyState,{title:'No images match these filters',action:'Clear filters'},'Remove a filter or search the whole library.')""")


add("Slider", "Inputs", 150, [
    ("label", "string", "Shown to the left in `mute`."),
    ("aria-label", "string", "Names the slider when it has no label."),
    ("value", "number", "The parent keeps the value: a drag asks for a new one through `onChange`, and the thumb shows it only once the parent sets it."),
    ("min", "number", "Default 0."),
    ("max", "number", "Default 100."),
    ("step", "number", "A slider over a few steps (tile sizes) runs over their indices, 0 to the count less one, with step 1."),
    ("valueText", "string", "The value in words, for a screen reader and the tooltip, such as `320 pixels`."),
    ("title", "string", "Tooltip; default the value in words."),
    ("fill", "boolean", "Stretches the track over the width it is given, beside its value in a form (board 198), instead of 96px."),
    ("disabled", "boolean", "Cannot move now: natively disabled and skipped by Tab, the track in `line`."),
    ("onChange", "(value: number) => void", "Called while the thumb is dragged, with the value it asks for."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:12,maxWidth:360}},h(A.Slider,{label:'Size',value:3,min:0,max:5,step:1,valueText:'320 pixels'}),h('div',{style:{display:'flex',alignItems:'center',gap:8}},h(A.Slider,{label:'Threshold',fill:true,value:60,valueText:'60 %'}),h('span',{className:'ap-mono'},'60 %')),h(A.Slider,{label:'Quality',value:80,disabled:true,valueText:'80'}))""",
    "A small slider for a value you set by feel, such as thumbnail size.",
    ["96px wide, in `accent`; with `fill` it takes the width it is given (a form's slider with its value beside it, board 198). The label sits to the left in `mute`. Disabled, the track is in `line`.",
     "Use only where the exact number does not matter. For a number that matters, use a Field.",
     "Over a few fixed steps, such as the tile sizes of the browser's toolbar (board 66), it runs over their indices and says the step in words with `valueText`; the keys that step the same value (Ctrl+ and Ctrl−) move it too."])

add("PlayerBar", "Actions", 170, [
    ("playing", "boolean", "Pause in place of Play."),
    ("at", "number", "The place, in seconds."),
    ("length", "number", "How long the video is, in seconds; the place's slider is disabled while it is 0."),
    ("atText", "string", "The place as the language writes it, `3:42`, before the slider, in mono."),
    ("lengthText", "string", "The length, `24:10`, after it."),
    ("placeText", "string", "The place for a screen reader, `3:42 of 24:10`."),
    ("volume", "number", "The sound's level, 0 to 100."),
    ("volumeText", "string", "The level in words, `80 %`."),
    ("muted", "boolean", "The sound is off: the speaker crossed, its slider at 0."),
    ("fullScreen", "boolean", "The button leaves full screen."),
    ("floating", "boolean", "Over the picture, in full screen: on `panel`, lifted as a Menu is. Else it lies on `raised` under the picture."),
    ("labels", "{ play: string; pause: string; mute: string; unmute: string; fullScreen: string; leaveFullScreen: string; place: string; volume: string }", "The buttons' tooltips, each with its key, and the names of the two sliders."),
    ("onToggle", "() => void", "Play or Pause, also Space on a slider."),
    ("onSeek", "(to: number) => void", "Called while the place is dragged, with the second it asks for."),
    ("onStep", "(by: -1 | 1) => void", "An arrow key on the place's slider: a step back or on, as the screen's own key for it."),
    ("onMute", "() => void", ""),
    ("onVolume", "(to: number) => void", ""),
    ("onFullScreen", "() => void", ""),
    ("children", "ReactNode", "Between the sound and full screen: the subtitles' MenuButton (board 258)."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:12,width:640}},h(A.PlayerBar,{playing:true,at:222,length:1450,atText:'3:42',lengthText:'24:10',placeText:'3:42 of 24:10',volume:80,volumeText:'80 %'}),h(A.PlayerBar,{floating:true,fullScreen:true,muted:true,at:0,length:84,atText:'0:00',lengthText:'1:24',placeText:'0:00 of 1:24',volume:80,volumeText:'80 %'}))""",
    "The controls of a video: Play or Pause, the place between its two times, the sound, full screen (board 256).",
    ["One bar under the picture as wide as the stage; `floating` over the picture's foot in full screen, where it goes after 2 seconds without the pointer or a key.",
     "The bar keeps nothing: the place, the level and what plays come from the parent, which hears what is asked.",
     "A slider let go by the pointer gives the focus back, so the arrow keys are the screen's again."])

add("IconPicker", "Inputs", 250, [
    ("icons", "IconName[]", "The icons to choose from, six to a row."),
    ("value", "IconName", "The chosen icon."),
    ("onChange", "(name: IconName) => void", "Called with the icon pressed."),
    ("iconLabel", "(name: IconName) => string", "The name of an icon, read out and shown as a tooltip. Default the icon's own name."),
    ("tints", "{value: 'ink' | 'cool' | 'warm', label: string}[]", "The colours to choose from, in a row under the icons; none, no row."),
    ("tint", "'ink' | 'cool' | 'warm'", "The chosen colour; the icons are drawn in it. Default `ink`."),
    ("onTint", "(tint: 'ink' | 'cool' | 'warm') => void", "Called with the colour pressed."),
    ("onClose", "() => void", "Called on Escape."),
    ("autoFocus", "boolean", "Move keyboard focus to the chosen icon when it appears."),
    ("aria-label", "string", "What the icon is for, such as `Icon of the pin`."),
], """h(A.IconPicker,{icons:""" + JS_PINS + """,value:'star',tint:'warm','aria-label':'Icon of the pin',tints:[{value:'ink',label:'Ink'},{value:'cool',label:'Slate'},{value:'warm',label:'Clay'}]})""",
    "A choice of an icon, and of its colour, for a thing the owner names: a pin in the sidebar.",
    ["Floats like a Menu: a `panel` with the menu's shadow, opened from a button or a menu item, closed by Escape or a click outside.",
     "Six icons to a row, 32px each. The chosen one is a `chip` fill with a 2px `accent` ring; the icons are drawn in the chosen colour.",
     "Arrow keys move between the icons, Up and Down by a row; Home and End go to the first and the last. Enter or Space chooses.",
     "The colours are tokens: `text` (ink), `thumb-cool` and `thumb-warm`, square swatches with the focus ring when chosen. They are something the owner chose, like a name, never a state, so never `ok`, `warn` or `danger`.",
     "A choice takes effect at once; there is no OK button."])

add("Breadcrumbs", "Navigation", 80, [
    ("items", "string[]", "The path, from the drive to the current folder."),
    ("badge", "string", "Short word at the right: `Library` when the folder is in the library."),
    ("aria-label", "string", "Names the landmark. Default `Folder path`."),
    ("onNavigate", "(index: number) => void", ""),
], """h('div',{style:{maxWidth:560}},h(A.Breadcrumbs,{items:['D:','references','environments'],badge:'Library'}))""",
    "The address bar: the path of the current folder, each part a button.",
    ["A `raised` well, 32px tall. The last part is the current folder, in `text` colour and semibold.",
     "The badge says whether the folder is in the library. Clicking the empty part of the well turns it into a Field for typing a path."])

add("FolderTile", "Content", 100, [
    ("name", "string", ""),
    ("count", "string", "What is inside, such as `640 images`."),
    ("selected", "boolean", ""),
    ("title", "string", "Tooltip, such as the full name."),
    ("onClick", "() => void", "Makes the tile a button of its own."),
    ("cut", "boolean", "On the clipboard, waiting for paste: the `opacity-cut` token, as an image tile's `cut`."),
], """h('div',{style:{display:'grid',gridTemplateColumns:'repeat(4,200px)',gap:8}},h(A.FolderTile,{name:'environments',count:'640 images'}),h(A.FolderTile,{name:'sketches',count:'88 images',selected:true}),h(A.FolderTile,{name:'Empty folder',count:'0 items'}),h(A.FolderTile,{name:'old poses',count:'12 images',cut:true}))""",
    "A folder in the grid view.",
    ["56px tall, `raised`, with the name and what is inside. Folders come before files.",
     "Selected is a 2px `accent` ring, the same as an image tile. Cut is the `opacity-cut` token, as an image tile's.",
     "With `onClick` it is a button. Without, it is a plain element, like an image tile: in a grid that takes the clicks and the arrow keys itself, the tab key does not stop on every folder."])

add("SelectionBar", "Feedback", 150, [
    ("summary", "string", "How many items are selected."),
    ("detail", "string", "Their total size, in mono type."),
    ("aria-label", "string", "Names the toolbar. Default `Selection`."),
    ("moreLabel", "string", "The More button's words; the buttons that do not fit go into it, at the bar's end."),
    ("overflow", "number", "For a still board: how many buttons before the last are drawn moved into More. The app measures."),
    ("moreOpen", "boolean", "For a still board: More's menu drawn open."),
    ("children", "ReactNode", "Buttons for what can be done with the selection; the last (Clear) always stays."),
], """col(h('div',{style:{width:640}},h(A.SelectionBar,{summary:'3 of 37 selected',detail:'7.9 MB'},h(A.Button,{size:'sm'},'Find images like these'),h(A.Button,{size:'sm'},'Tags'),h(A.Button,{size:'sm'},'Add to favourites'),h(A.Button,{size:'sm'},'Copy path'),h(A.Button,{size:'sm',variant:'primary'},'Clear'))),h('div',{style:{width:520}},h(A.SelectionBar,{summary:'3 of 37 selected',moreLabel:'More',overflow:3},h(A.Button,{size:'sm'},'Find images like these'),h(A.Button,{size:'sm'},'Tags'),h(A.Button,{size:'sm'},'Add to favourites'),h(A.Button,{size:'sm'},'Make a sequence of 3'),h(A.Button,{size:'sm'},'Write metadata files…'),h(A.Button,{size:'sm'},'Copy path'),h(A.Button,{size:'sm',variant:'primary'},'Clear'))))""",
    'A bar that appears at the bottom of the grid while items are selected.',
    ['`accent` fill with `on-accent` text. Buttons inside are outlined.',
     'It replaces nothing: the grid stays usable above it. Esc clears the selection and hides the bar.',
     "It sits at the foot of whatever holds the picked items: the browse grid, Find similar's and Palette like's results and a look-alike group's files (board 112), a list of files (Missing), a Table that picks several (the Queue's failed and processed files, board 108; Descriptions), a group's copies on Duplicates (board 107). One bar for one list; a screen with two lists shows the bar of the one picked in.",
     "**When it shows** (board 113, D1): where a click on an item also shows it beside the list (a Table's row and its details, a copy's card on Duplicates), the arrows choose the item alone and the bar shows from two picked, so it never repeats the item's own buttons; in a grid of files the arrows move only the cursor and the bar shows from one.",
     "**Files picked get one bar** (board 112): Show in Explorer for one, Find similar (Find images like these on several; only with images among the files, greyed with its reason while it cannot run, as the menu's line), Tags, Add to favourites, Add to a collection, Make a sequence of N in the browse grid from two files (board 117; the results of Find similar, Palette like and a look-alike group leave it out: they span folders, ranked by likeness), Suggest tags while an image similarity model is in use, Describe now while a description model is in use, Write metadata files…, Copy path, then the screen's own buttons (the look-alikes' Take these N out of the group), then Clear: the same buttons, order and words on every screen of files. Tags or names picked keep a panel beside their Table instead, with the bar's words.",
     "**The summary** (board 113, D8): `N of total selected` on every bar and panel, with the list's noun where it has one (`3 of 6 copies selected`); Review's ticks keep `ticked`. The buttons say what they act on with the count (`Try these 3 again`). A button that cannot act on the picked stays, greyed, its reason as its tooltip; Clear comes last, `sm`, `primary`. The exception is a panel beside a Table that picks tags or names (the tag manager's Merge, Review's new names' Create): its own action stays the primary button and Clear is quiet, still last.",
     "**When the buttons do not fit** (board 119): those that do not fit move, in their order from the end, into a More button (`moreLabel`) at the bar's end, after Clear; the last button, Clear, always stays in the bar. The room is measured (a ResizeObserver on the bar, and again when a button's words change); a button moved keeps its words, its greyed state and its reason, as a line of More's menu, which the keys open (Down) and walk as every Menu. The bar never wraps and never scrolls."])

add("PropertyList", "Content", 200, [
    ("items", "{label, value, mono?, clamp?}[]", "The rows. `mono` sets the value in mono type, for paths and raw text; `clamp` shows at most that many lines, then a button."),
    ("moreLabel", "string", "Label of the button under a clamped value. Default `Show all`."),
], """h('div',{style:{maxWidth:420}},h(A.PropertyList,{items:[{label:'Name',value:'aemeath_fullbody_03.jpg'},{label:'Folder',value:'D:\\\\Refs\\\\Characters',mono:true},{label:'Size',value:'2.4 MB'},{label:'parameters',mono:true,clamp:3,value:'full body, long coat, winter street, soft rim light, looking back, detailed fabric folds, muted palette, three-quarter view, overcast, film grain, shallow depth of field, 50mm, studio backdrop, reference sheet'}]}))""",
    "Labels and their values, one pair to a row: the facts of a file, the metadata it carries.",
    ["A `dl`. The label column is 96px wide, in `mute`; the value wraps anywhere and can be selected.",
     "A value in mono type is shown as written: paths, text read from a file.",
     "A long value can stop after a few lines, with a plain button under it that shows the rest."])

add("DownloadRow", "Feedback", 300, [
    ("name", "string", "What is downloaded: a model, the GPU pack, a part of it."),
    ("mark", "string", "A few words beside the name that set it apart, such as `Recommended`: outlined in `line`, 12px. Never a state: the state is the status."),
    ("detail", "string", "Its sizes in mono type, such as `1.27 GB · 2.5 GB of GPU memory`."),
    ("state", "'waiting' | 'downloading' | 'paused' | 'checking' | 'done' | 'failed'", "Sets the colour of the word and the bar. Default `waiting`."),
    ("status", "string", "The state in words, beside the name: `Downloading`, `Paused`, `Checking`, `Ready`, `Failed check`."),
    ("value", "number", "How far, from 0 to max; the bar is drawn while downloading, paused or checking."),
    ("max", "number", "Default 100."),
    ("progress", "string", "Under the bar: how many of how many, and how long."),
    ("pauseLabel", "string", "Label of the pause button, shown while downloading."),
    ("onPause", "() => void", ""),
    ("resumeLabel", "string", "Label of the resume button, shown while paused."),
    ("onResume", "() => void", ""),
    ("action", "string", "Label of one more button, such as `Try again` or `Remove`."),
    ("primary", "boolean", "Make that button primary, when it is the one thing to do."),
    ("onAction", "() => void", ""),
    ("ground", "'panel'", "Use on a `raised` surface, such as a purpose's Card on Models (board 99): the `panel` fill, so the row still stands out."),
    ("children", "ReactNode", "A line under it: what failed, what happens next."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:8,maxWidth:620}},h(A.DownloadRow,{name:'PixAI tagger v0.9',detail:'1.27 GB',state:'downloading',status:'Downloading',value:41,progress:'520 MB of 1.27 GB · about 1 min left',pauseLabel:'Pause'}),h(A.DownloadRow,{name:'JoyTag',detail:'366 MB',state:'paused',status:'Paused',value:63,progress:'231 MB of 366 MB · paused by you',resumeLabel:'Resume'}),h(A.DownloadRow,{name:'SigLIP 2 so400m',detail:'2.28 GB',state:'checking',status:'Checking',value:80,progress:'Checking the files'}),h(A.DownloadRow,{name:'WD EVA02-Large v3',detail:'1.26 GB',state:'failed',status:'Failed check',action:'Try again'},'model.onnx is not the file the catalogue names. It was not used.'),h(A.DownloadRow,{name:'GPU pack',detail:'1.9 GB',state:'done',status:'Ready'}),h(A.DownloadRow,{name:'SigLIP 2 so400m/16, 384 px',mark:'Recommended',detail:'2.28 GB · about 1.8 GB of GPU memory',state:'waiting',status:'Not installed',action:'Accept and download',primary:true}))""",
    "One download in a list: its name and sizes, its state in words, a bar while it runs, and pause and resume.",
    ["A `raised` row, `radius-md`. The name in the strong body weight, the sizes in mono, the state as a Status: `idle` while waiting, downloading or checking, `warn` paused, `ok` done, `danger` failed.",
     "The bar is a Progress under the line, `warn` while paused, with the counts and the time left under it.",
     "While it downloads the row has Pause; while paused, Resume. One more button may follow, such as `Try again` on a failed check.",
     "A line under the row says what failed or what comes next; on a failed row it is in `danger`. On the Models tab the body holds the model's description, its licence as a plain LicenceBlock and a level 3 Disclosure for getting the files by hand.",
     "A mark beside the name, such as `Recommended`, outlined in `line`: what sets the row apart, never its state.",
     "Inside a raised Card (a purpose on Models, board 99) the row takes `ground: 'panel'`: the `panel` fill on the `raised` card, as a Field's well does.",
     "The words are the screen's: the row writes no text of its own."])

add("LicenceBlock", "Content", 300, [
    ("name", "string", "What the licence covers: a model, the runtime, a part of the GPU pack. Left out inside a row that names it already, as a plain block in a model's DownloadRow."),
    ("licence", "string", "The licence's short name or SPDX ID, such as `Apache-2.0`."),
    ("summary", "string", "One plain line on what it allows."),
    ("source", "string", "Where the files come from, in mono: repository and commit."),
    ("note", "string", "A warning in `warn`, such as `Non-commercial licence` or `Licence not clear`."),
    ("accepted", "string", "Shown in `ok` once accepted, such as `Accepted 30 Nov 2026`."),
    ("readLabel", "string", "Label of the plain button that shows the text, such as `Read the licence`."),
    ("onRead", "() => void", ""),
    ("cardLabel", "string", "Label of the plain button that opens the model card."),
    ("onCard", "() => void", ""),
    ("open", "boolean", "Show the text under the block; the read button says `aria-expanded` with it (Button's `expanded`)."),
    ("plain", "boolean", "No ground and no padding, when it sits inside a raised row, such as a model's DownloadRow on the Models tab."),
    ("children", "ReactNode", "The licence text, shown as written in a scrolling well while open."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:8,maxWidth:620}},h(A.LicenceBlock,{name:'PixAI tagger v0.9',licence:'Apache-2.0',summary:'Use, change and share it for anything, keeping its notices.',source:'deepghs/pixai-tagger-v0.9-onnx @ d8cf666',readLabel:'Read the licence',cardLabel:'Model card'}),h(A.LicenceBlock,{name:'cuDNN 9',licence:'NVIDIA cuDNN SLA',summary:'Proprietary. Used on this computer with an NVIDIA GPU; not shared further.',readLabel:'Hide the licence',open:true},'NVIDIA cuDNN SOFTWARE LICENSE AGREEMENT\\n\\nThis license agreement, including exhibits attached ("Agreement") is a legal agreement between you and NVIDIA Corporation ...'),h(A.LicenceBlock,{name:'my-tagger',licence:'CC-BY-NC-4.0',note:'Non-commercial licence',summary:'Added by hand. Not for any use that earns money.',readLabel:'Read the licence'}))""",
    "The terms of a download, shown before it starts and in About › Licences: the licence's name, a plain line, the source, and the text.",
    ["A `raised` block, `radius-md`. The name in the strong body weight, the licence's ID in a `chip` in mono beside it.",
     "Under it the plain line in `mute`, then the source in mono: repository and commit.",
     "A licence that is non-commercial or not clear carries a note in `warn`, in words. Once accepted, the date in `ok`.",
     "Plain buttons for the text and the model card. The text opens under the block, in mono on the `panel` ground, scrolling after 200px; it can be focused and read with the keys. The button that shows the text is a Button with `expanded` (`aria-expanded`), `true` while the text is open.",
     "Plain: no ground and no padding, inside a raised row such as a model's DownloadRow.",
     "The words are the screen's: the block writes no text of its own."])

# Round A (item 15): the kept components and what was merged into them. Decisions in ADR 0023, "One pattern, one component".

add("Heading", "Content", 420, [
    ("level", "1 | 2 | 3 | 4", "1: the title of a tab's page (20px). 2: what a panel shows (15px, the default). 3: the label over a group of a sidebar or a panel (12px, `mute`). 4: the header over a group of items in a grid or a list (13px strong, a line under it)."),
    ("title", "string | ReactNode", "The heading's words."),
    ("meta", "string", "A few words beside the title, in `mute`, such as the kind and the place."),
    ("count", "string", "How many, beside the title, as text the screen formatted (`2,104`): `count` type at levels 1 to 3, a count Badge at level 4."),
    ("note", "string", "Short text at the right, in `mute`."),
    ("open", "boolean", "With it, or with `defaultOpen` or `onToggle`, the heading folds: the chevron and the title are one button. Leave out to let it keep its own state."),
    ("defaultOpen", "boolean", "Open at first, keeping its own state."),
    ("onToggle", "(open: boolean) => void", "Called with the new state when the fold is pressed."),
    ("toggleLabel", "string", "Tooltip of the fold, such as `Hide sites`."),
    ("summary", "string", "One line at the right while folded, such as kind, size and dimensions."),
    ("action", "string", "Label of one small button at the right, such as `Copy all`."),
    ("onAction", "() => void", ""),
    ("end", "ReactNode", "One control at the right in place of `action`, such as a MenuButton, or a row of them (a fragment of Buttons, such as Models' and the Queue's failures' and Faces' buttons, board 167): `space-2` apart, wrapping under the title when narrow."),
    ("sticky", "boolean", "Stays at the top of the scrolling panel while its group is scrolled; `panel` ground."),
    ("flush", "boolean", "Level 3 only: the label without its 4px by 8px padding, its words in line with the content under it, for a group inside a panel, a card or a box of facts (the viewer's panel, Models' cards, the Queue's image engine). In a sidebar it keeps the padding, in line with the rows' icons."),
    ("onClick", "() => void", "Level 4: makes the whole header a button, such as one that selects the group's items. Not with a fold. A pressed heading draws no `action` or `end`, which would be a control inside its button."),
    ("tooltip", "string", "Tooltip of the heading."),
    ("oneLine", "boolean", "The title kept whole on one line; the meta, the note and the summary give way, cut with an ellipsis (a role's name on Models)."),
    ("children", "ReactNode", "One or two lines under the title, in `mute`: what it is, or what to do. Levels 1 and 2."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:14,maxWidth:560}},h(A.Heading,{level:1,title:'Tags'},'Which tags show in the sidebar, on the tiles and in the viewer.'),h(A.Heading,{title:'hatsune miku',meta:'Character · vocaloid',count:'38 files'},'Suggested for 38 files, 80% to 94%.'),h(A.Heading,{level:3,title:'Library folders'}),h('div',{style:{padding:12,borderRadius:8,background:'var(--raised)'}},h(A.Heading,{level:3,flush:true,title:'Image engine'}),h('span',null,'Ready')),h(A.Heading,{level:3,title:'Sites',defaultOpen:true,action:'Choose'}),h(A.Heading,{level:4,title:'November 2026',count:'212',note:'Newest first'}),h(A.Heading,{level:2,title:'File',defaultOpen:false,summary:'JPEG · 2.4 MB · 2480 × 3508'}))""",
    "One heading, four levels: the title of a page, of a panel, of a group in a sidebar, of a group of items. Any level can fold.",
    ["Level 1 is the one title of a tab's page, such as a section of Settings: 20/28, 600.",
     "Level 2 is what a panel shows (a group of duplicates, a batch, a tag): the `title` type, with a few words in `mute` and a count beside it, and one or two lines under it. One per panel, at its top.",
     "Level 3 is the label over a group of a sidebar or a panel: the `label` type in `mute`, sentence case, no letter spacing. The raw `section-label` spans are gone. It stays on one line: a title longer than the sidebar is cut with an ellipsis, so its count and its control at the right stay beside it.",
     "Round 4: `flush` takes the level 3 label's padding away, for a group inside a panel, a card or a box of facts, where its words line up with what is under them. In a sidebar it keeps the padding. A screen never takes the padding away in its own stylesheet.",
     "A level 3 heading after something in a page or a panel stands `space-heading` (16px) below it; in a sidebar section (Disclosure level 3) `space-2`; at the top of a Card none. A screen never adds its own margin or padding to a heading (board 101).",
     "Level 4 is the header over a group of items in a grid or a list: the strong body weight, a count Badge, the `line` divider under it; `sticky` keeps it at the top while its group scrolls, `onClick` makes it a button. A level 4 heading that is a button as a whole draws no `action` and no `end`: a control inside a button is never drawn.",
     "Folding is the same at every level: the chevron (right when folded, down when open) and the title are one button with `aria-expanded`. The heading folds nothing itself; the screen draws the group only while it is open, or uses Disclosure, which does that.",
     "At the right, at most: a note, the summary while folded, and one small button or control.",
     "Levels are the heading tags `h1` to `h4`. Never a raw `h2` or a styled span in a view.",
     "Round 4c: the old names SectionLabel (level 3) and GroupHeader (level 4) are removed; every screen uses Heading."])

add("Disclosure", "Content", 420, [
    ("title", "string", "The name of the section."),
    ("level", "2 | 3", "The Heading's level: 2 in a panel (default), 3 for a section of a sidebar, its rows indented under the heading's words."),
    ("look", "'sidebar' | 'panel'", "Level 3 only: where the section stands. `sidebar` (default) indents its rows under the heading's words; `panel` keeps the body's gap and no indent, for a group inside a panel or a dialog (an extension's `section` in the viewer)."),
    ("meta", "string", "As Heading."),
    ("count", "string", "As Heading."),
    ("open", "boolean", "Leave out to let it keep its own state."),
    ("defaultOpen", "boolean", "Default closed."),
    ("onToggle", "(open: boolean) => void", "Called with the new state when the heading is pressed."),
    ("summary", "string", "One line shown at the right while it is closed, such as kind, size and dimensions."),
    ("action", "string", "Label of one small button at the right, such as `Copy all`."),
    ("onAction", "() => void", ""),
    ("end", "ReactNode", "As Heading: one control at the right in place of `action`, such as a MenuButton."),
    ("toggleLabel", "string", "As Heading: the fold's tooltip, such as `Hide pinned`."),
    ("drop", "{over, onDragEnter?, onDragOver?, onDragLeave?, onDrop?}", "Makes the whole section a DropTarget (edge inside), with DropTarget's props: the dashed outline while `over`. The sidebar's Pinned takes a drag this way; the line where the drop goes between its rows is `ap-drop-line`."),
    ("children", "ReactNode", "The body, drawn only while it is open."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:12,maxWidth:420}},h(A.Disclosure,{title:'File',summary:'JPEG · 2.4 MB · 2480 × 3508'},'Hidden while closed.'),h(A.Disclosure,{title:'Metadata',defaultOpen:true,action:'Copy all'},h(A.PropertyList,{items:[{label:'Camera',value:'Canon EOS R6'},{label:'Lens',value:'RF 50mm F1.8 STM'}]})),h('div',{style:{width:228,display:'flex',flexDirection:'column'}},h(A.Disclosure,{level:3,title:'Pinned',defaultOpen:true},h(A.SidebarRow,{icon:'star',tint:'warm',label:'Poses to study'}),h(A.SidebarRow,{icon:'palette',tint:'cool',label:'Colour keys'})),h(A.Disclosure,{level:3,title:'To sort out',defaultOpen:true},h(A.SidebarRow,{icon:'tag',label:'Review',count:'1,204'}),h(A.SidebarRow,{icon:'images',label:'Duplicates',count:'38'})),h(A.Disclosure,{level:3,title:'This PC',defaultOpen:false})),h('div',{style:{width:228,display:'flex',flexDirection:'column'}},h(A.Disclosure,{level:3,title:'Pinned',defaultOpen:true,drop:{over:true}},h(A.SidebarRow,{icon:'star',tint:'warm',label:'Poses to study'}),h('div',{className:'ap-drop-line'}),h(A.SidebarRow,{icon:'palette',tint:'cool',label:'Colour keys'}))))""",
    "A section that folds: a folding Heading and its body. The one way to fold a section.",
    ["It is a Heading with a fold, at level 2 (or 3 in a sidebar), and the body under it, drawn only while open. The panel remembers which sections are open.",
     "At level 3 it is a section of a sidebar (board 65): 16px above the heading, 2px below it, and the rows indented 12px, so a row's icon sits under the heading's words. A level 3 Heading inside the body, such as a tag kind under Tags in this view, takes 8px above it. The sidebar adds no gap of its own.",
     "Where the screen draws the group itself, such as a sidebar whose rows are windowed, it uses a folding Heading alone; the fold looks and works the same.",
     "Round A: SectionLabel's own fold button is gone; every fold is this one.",
     "Round 4: given `drop`, the section is a DropTarget: the dashed outline inside its edge while a drag it takes is over it; a folded section opens under the drag. A screen never builds a section by hand to take a drop."])

add("Badge", "Content", 70, [
    ("variant", "'count' | 'alert' | 'key'", "Plain count, a count needing attention, or a key hint. Default `count`."),
    ("children", "ReactNode", "The number or key name."),
    ("marked", "boolean", "A key a search found (the guide's search, board 141): a `stroke-strong` ring in `accent` around the key."),
], """row(h(A.Badge,null,'12,480'),h(A.Badge,{variant:'alert'},'3'),h(A.Badge,{variant:'key'},'F2'),h(A.Badge,{variant:'key'},'Ctrl K'),h(A.Badge,{variant:'key',marked:true},'Ctrl'),h(A.Badge,{variant:'key',marked:true},'Z'))""",
    "A number beside a name, a number that needs attention, or a key hint. Never a state.",
    ["`count`: mono 12 in `mute`, beside a name (a folder, a tag, a group).",
     "`alert`: the same number on an `accent` pill, when it waits for the owner (Review's count when something is new).",
     "`key`: a key or chord on a `chip`, such as `Ctrl K`.",
     "`marked`, on a key: the search found this key. The `mark` fill of Marked does not read on a `chip`, so the whole key takes a `stroke-strong` ring in `accent`, and a Marked inside it draws no fill. The ring is square to the key and has no gap, so it is never taken for the keyboard focus (`ring`).",
     "Round A roles: a Badge says how many or which key. A state (running, paused, failed, ready) is always a Status, and what a file is (photo, art) a MediumBadge."])

add("Status", "Content", 170, [
    ("tone", "'ok' | 'warn' | 'danger' | 'idle'", "Default `idle`."),
    ("icon", "IconName", "Replaces the dot, such as `pause` or `lock`, in the tone's colour."),
    ("detail", "string", "A few words after the state, in `mute`: why, or since when."),
    ("action", "string", "Label of one small plain button after it, such as `Resume`."),
    ("onAction", "() => void", ""),
    ("actionState", "{ disabled?: boolean; reason?: string; busy?: boolean }", "The button disabled, with its reason (Button `reason`), or busy while its press is under way (Button `busy`), as an extension's action item asks (board 198)."),
    ("shape", "'pill'", "The window's summary of the background work: a 30px pill at the right of the tab strip, `panel` ground, one per window."),
    ("ground", "'raised'", "Pill only: on a `panel` surface."),
    ("onOpen", "() => void", "Pill only: makes the words a button that opens the details."),
    ("menu", "ReactNode", "Pill only: a small MenuButton in place of the button, such as the one Pause with its lengths (board 174): 22px tall with round ends, as the button. Leave out `action` with it."),
    ("children", "ReactNode", "The state in a word or two. Required: colour never stands alone."),
], """col(row(h(A.Status,{tone:'ok'},'Up to date'),h(A.Status,{tone:'warn'},'Paused'),h(A.Status,{tone:'danger'},'Failed'),h(A.Status,null,'Waiting')),row(h(A.Status,{tone:'warn',icon:'pause',detail:'by you, 14:02',action:'Resume'},'Paused'),h(A.Status,{tone:'ok',detail:'148,212 files'},'Watching')),h('div',{style:{padding:10,borderRadius:8,background:'var(--bg)'}},row(h(A.Status,{shape:'pill',tone:'ok',action:'Pause',onOpen:function(){}},'Tagging 62 of 140'),h(A.Status,{shape:'pill',tone:'warn',icon:'pause',action:'Run now'},'Paused while you work'),h(A.Status,{shape:'pill',tone:'ok',onOpen:function(){},menu:h(A.MenuButton,{label:'Pause',size:'xs',items:['For 1 hour','Until tomorrow','Until I resume']})},'Thumbnails 1,204 of 3,310'))))""",
    "The one way to show a state: a coloured dot (or an icon) and a word, for a job, a model, a drive, a folder, a download.",
    ["An 8px dot in `ok`, `warn`, `danger` or `mute`, followed by the word in `text` colour; an icon may take the dot's place, in the same colour.",
     "One or two words: `Up to date`, `Paused`, `Failed`, `Waiting`. A `detail` in `mute` may say why; one small plain button may follow.",
     "The state and its detail wrap only between words, never inside one, even where the box around them breaks anywhere (a Facts value): a word breaks only when it alone is wider than the space.",
     "`shape: 'pill'` is the window's one summary of the background work, at the right of the tab strip, with at most one button: `action`, the smallest Button, or `menu`, one MenuButton in its place (the one Pause, board 174).",
     "Round A: a Badge never shows a state; raw coloured words (`color: var(--ok)`) in a view become a Status. Round 4c: the old name StatusPill is removed; the pill is `shape: 'pill'`."])

add("StatusBar", "Content", 200, [
    ("items", "{key, tone, icon?, label, detail?, title?, onOpen?(button)}[]", "The segments at the right, in a fixed order: each a Status (`tone`, `icon`, the `label` in a word or two, its `detail` in `mute`), a rule between them. With `onOpen` the segment is a button: a click, Enter or Space opens the place that says the rest (the Queue at its section). It is given the segment's button, so that a Popover can open `above` it; `title` is its tooltip, a fact to a line. A segment with nothing to say is left out; the others keep their order."),
    ("start", "ReactNode", "The screen's own counts at the left, in `mute`: the open folder's folders, files and selected (Browse). Nothing on other screens."),
    ("end", "string", "The app's version at the right, in `count` type."),
    ("hovered", "string", "The key of the segment under the pointer, for a still board."),
    ("focused", "string", "The key of the segment holding the keyboard focus, for a still board."),
    ("aria-label", "string", "Names the line: Status bar."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:12}},h(A.StatusBar,{'aria-label':'Status bar',start:[h('span',{key:1},'3 folders, 412 files'),h('span',{key:2},'2 selected')],end:'0.9.4',hovered:'models',items:[{key:'light',tone:'ok',label:'Thumbnails',detail:'1,204 of 3,310',onOpen:function(){}},{key:'models',tone:'warn',icon:'pause',label:'Models held',detail:'a full-screen program',onOpen:function(){}},{key:'worker',tone:'ok',label:'Image engine',detail:'2 models loaded',onOpen:function(){}},{key:'server',tone:'idle',label:'Model server',detail:'stopped',onOpen:function(){}},{key:'failed',tone:'danger',icon:'alert',label:'37 failed',onOpen:function(){}}]}),h(A.StatusBar,{'aria-label':'Status bar',end:'0.9.4',focused:'worker',items:[{key:'light',tone:'idle',label:'Up to date',detail:'last at 21:52',onOpen:function(){}},{key:'worker',tone:'danger',icon:'alert',label:'Image engine',detail:'stopped after 3 crashes',onOpen:function(){}}]}))""",
    "The window's last line, under every tab: the screen's counts at the left, a segment per part of the background work, the version at the right.",
    ["One line, `control-sm` tall, `raised` ground with a rule above, 12px `mute` type; it never wraps and never grows a second row (board 110).",
     "Segments in a fixed order: light work, the models (a hold of the graphics card is their reason, not a segment), the image engine, the model server, the files that failed, work started elsewhere. One with nothing to say leaves; the others never move. Counts are tabular figures, so a count that grows a digit moves nothing.",
     "Each segment is a Status in a button with `onOpen`: `chip` under the pointer, the inset ring (`ring-inset`) with the keyboard focus; a click, Enter or Space opens the Queue at its section, or a Popover over the segment when there is no place to go to: NSFW files are hidden, the first segment for as long as they are (board 233). A segment never acts by itself: Pause, Resume and Run now stay on the pill (Status `shape: 'pill'`) and in the Queue.",
     "The words are the Queue's, from the screen; the bar writes no text of its own. Its tooltip gives the facts the section's heading gives.",
     "Narrow: under 720px the details go, under 480px the counts at the left; a segment's word and dot or sign always stay, colour never alone.",
     "It is a `footer` landmark, not a live region: the pill is the window's status, so a screen reader is not read every count.",
     "Replaces the browser's status line, drawn by hand before; one pattern, one component."])

add("Toast", "Feedback", 150, [
    ("children", "ReactNode", "What just happened, in one line."),
    ("actions", "UiAction[]", "At most two, each `{label, onClick, variant?, icon?, pressed?, title?, keys?}` (UiAction, as JobCard's): `Undo` where the app can undo it, and one more such as `Show the result`. A toast draws them all alike, so it reads only `label`, `onClick`, `title` (its tooltip) and `keys`: the key that does the same, one text per key (`['Ctrl', 'Z']`), drawn after the label as outlined key faces in the button's own text colour, hidden from screen readers (board 184)."),
    ("action", "string", "For a board only: one action by its label. In the app `actions` is the one way."),
    ("onAction", "() => void", ""),
    ("tone", "'danger'", "Something failed: a `danger` bar at the left. The words say what failed."),
    ("onClose", "() => void", "Adds the close button."),
    ("onTimeout", "() => void", "Called when it leaves by itself: after 6 s, or 10 s with an action, or 30 s with `long`, counted again once the pointer leaves it. Never for a `danger` toast."),
    ("closable", "boolean", "For a board only: draws the close button without `onClose`."),
    ("closeLabel", "string", "Names the close button. Default `Close`."),
    ("from", "string", "An extension's toast: `From Source lookup`, after the text in a quieter tone, so the owner knows whose words they are."),
    ("long", "boolean", "Stays 30 s (`TOAST_LONG_MS`) in place of 6 or 10: the undo of a step of many files, such as a bulk answer in Duplicates or Review, so it can be reached (board 172)."),
], """col(h(A.Toast,{action:'Undo'},'Moved 4 files to the recycle bin'),h(A.Toast,{actions:[{label:'Undo',keys:['Ctrl','Z'],title:'Undo (Ctrl Z)'},{label:'Show the result'}],onClose:function(){}},'212 files imported from Downloads\\\\refs'),h(A.Toast,{tone:'danger',actions:[{label:'Show'}],onClose:function(){}},'3 files could not be moved'))""",
    "What just happened, in one line, with at most two actions. Always inside the one ToastHost.",
    ["`accent` fill, `on-accent` text, `radius-md`, the shadow of things that float. Actions are small `on-accent` buttons.",
     "At most two actions: Undo first where the app can undo it, then one more (`Show`, `Show the result`). Ctrl+Z does what Undo does, and Undo says so: its `keys` (`Ctrl`, `Z`) follow the label as two key faces, a 1px inset outline in the button's own colour (`accent`, never `on-accent`), mono 11px, hidden from screen readers; its `title`, `Undo (Ctrl Z)`, is its tooltip (board 184).",
     "It leaves by itself after 6 seconds, or 10 with an action, or 30 with `long` (the undo of a step of many files, board 172); the pointer over it holds it, and so does the focus in it (an action reached by Tab stays until the focus leaves), with no change to the look. The close button takes it away at once.",
     "A failure keeps its toast until it is closed, with a `danger` bar; the words say what failed.",
     "Round A: one host for every toast (the app had two, Notice and the export's toast).",
     "Round 4: actions are UiActions, the one shape of an action handed to a component: `{label, onClick, variant?, icon?, pressed?, title?, keys?}`. `action` and `closable` are a board's shorthands; the app passes `actions` and `onClose`."])

add("ToastHost", "Feedback", 200, [
    ("children", "ReactNode", "The Toasts, oldest first; the last three are shown."),
    ("inline", "boolean", "Draw in place, for a board; in the app it sits at the bottom centre of the window."),
], """h(A.ToastHost,{inline:true},h(A.Toast,{action:'Undo'},'hatsune miku confirmed on 36 files'),h(A.Toast,{actions:[{label:'Undo'},{label:'Show the result'}],onClose:function(){}},'212 files imported from Downloads\\\\refs'))""",
    "The one place toasts appear: bottom centre of the window, above the selection bar.",
    ["One per window. Every toast of the app goes through it: undo, an import's result, an export, a failure.",
     "At most three at once, newest at the bottom; an older one leaves when a fourth comes.",
     "It is a polite live region: a screen reader reads a new toast once.",
     "Round A (item 15): replaces the app's two hosts (Notice and the export's toast)."])

add("Popover", "Feedback", 460, [
    ("title", "string", "A short heading at the top, with the close button."),
    ("children", "ReactNode", "What it holds: a list to tick, a short form, a few facts."),
    ("footer", "ReactNode", "Buttons at the bottom right."),
    ("width", "number", "Width in px. Default: its content, at least 240."),
    ("at", "{x, y}", "Where it floats, in px of the window: the pointer, or under the control that opened it. Without it, it is drawn in place."),
    ("above", "boolean", "With `at`: it opens above that point, its foot on it, as over a part of the StatusBar at the window's foot."),
    ("onClose", "() => void", "Escape, a press outside, or the close button."),
    ("closable", "boolean", "Draws the close button without `onClose`, for a board only: in the app `onClose` is always given."),
    ("closeLabel", "string", "Names the close button. Default `Close`."),
    ("autoFocus", "boolean", "Move keyboard focus into it when it appears."),
    ("aria-label", "string", "Names it when it has no title."),
], """h(function(){var s=React.useState(null),r=React.useRef(null);function open(b){var q=b.getBoundingClientRect();s[1]({x:q.left,y:q.top-4});}React.useEffect(function(){var b=r.current&&r.current.querySelector('.ap-statusbar__seg');if(b)open(b);},[]);return h('div',{ref:r,style:{display:'flex',flexDirection:'column',gap:190,alignItems:'flex-start'}},h(A.Popover,{title:'Choose tags',width:280,onClose:function(){},footer:h(A.Button,{size:'sm',variant:'plain'},'Clear the pins')},h(A.Field,{search:true,placeholder:'Find a tag'}),h(A.Checkbox,{defaultChecked:true,label:'hatsune miku'}),h(A.Checkbox,{defaultChecked:true,label:'armor'}),h(A.Checkbox,{label:'rim light'})),h('div',{style:{width:'100%'}},h(A.StatusBar,{'aria-label':'Status bar',start:'89 files',end:'0.9.4',items:[{key:'nsfw',tone:'idle',label:'NSFW files are hidden',title:'Files and folders marked NSFW are not listed',onOpen:function(b){if(s[0])s[1](null);else open(b);}},{key:'light',tone:'ok',label:'Up to date'}]})),s[0]?h(A.Popover,{title:'NSFW files are hidden',width:320,at:s[0],above:true,onClose:function(){s[1](null);},footer:h(A.Button,{size:'sm',variant:'primary'},'Show NSFW files')},'Files and folders marked NSFW are not listed, searched or counted in this window.'):null);})""",
    "What floats over the screen and is not a menu: a list to tick, a short form, a few facts, placed at the pointer or under the control that opened it.",
    ["A `panel` with `radius-md` and the menu's shadow. A title and a close button when it has a title; buttons at the bottom right when it has any.",
     "Placed under the control that opened it, or at the pointer for a right click, moved as far as needed to be on screen whole. Over a control at the window's foot it opens `above`, 4px from it: the StatusBar's part that says NSFW files are hidden (board 233).",
     "In the app the place is the work of `Floating`, a helper for layout with the same `at` and `above` (and `align`, `passThrough`), which holds a Menu and a field's list as well; it has no look of its own, so it is no component here.",
     "Escape, a press outside with either button (a click or a right click), or the close button closes it. A right click outside closes it and opens that place's menu in the same press. Keys pressed in it stay in it: the screen's own keys do not act under it.",
     "It floats on the `layer-float` layer with the `shadow-float` elevation, as a Menu does.",
     "A list of choices is a Menu, not a Popover. A question that blocks is a Dialog.",
     "Round A (item 15): the app's `views/Popover.tsx` moves into the system under this name."])

add("MenuButton", "Navigation", 330, [
    ("label", "string", "The button's words, or the Picker's label before the value."),
    ("value", "string", "With it, the button looks like a Picker: the current choice in a well."),
    ("items", "Menu items", "The Menu's items."),
    ("onSelect", "(value: string) => void", "Called with the item chosen; the menu closes."),
    ("open", "boolean", "Leave out to let it keep its own state; `defaultOpen` draws it open on a board."),
    ("defaultOpen", "boolean", "Open at first, keeping its own state."),
    ("onOpenChange", "(open: boolean) => void", ""),
    ("variant", "'quiet' | 'plain'", "The Button's look when there is no value. Default `quiet`."),
    ("size", "'md' | 'sm' | 'xs'", "As Button."),
    ("icon", "IconName", "Icon before the label."),
    ("iconOnly", "boolean", "Square icon button, such as a row's `More`; give it an `aria-label`."),
    ("fill", "boolean", "Picker look: stretch to the container."),
    ("mono", "boolean", "Picker look: the value in mono type, for paths."),
    ("disabled", "boolean", "Drawn as a disabled Button or Picker; it does not open."),
    ("align", "'start' | 'end'", "Which edge of the button the menu lines up with. Default `start`."),
    ("aria-label", "string", "Names the button, such as an icon-only `More`."),
    ("menuLabel", "string", "Names the Menu when it differs from the button: `Find similar in`. Default the `aria-label`, else the label."),
    ("title", "string", "Tooltip."),
], """h('div',{style:{display:'flex',gap:12,alignItems:'flex-start',minHeight:290}},h(A.MenuButton,{label:'Found from',value:'Any source',items:['Any source','-','File name','Metadata','Sidecar','Download record','-','Tagger: PixAI v0.9','Tagger: WD EVA02','Image model (SigLIP): description','Image model (SigLIP): your examples'],defaultOpen:true}),h(A.MenuButton,{label:'More',icon:'tag',size:'sm',items:['Choose tags','Hide artists','-','Manage tags']}),h(A.MenuButton,{label:'Folder',value:'D:\\\\Refs\\\\Armor',mono:true,items:['D:\\\\Refs\\\\Armor']}),h(A.MenuButton,{label:'Sort',value:'Newest first',disabled:true,items:['Newest first']}))""",
    "A button that opens a Menu under itself: the one way a screen opens a menu from a button.",
    ["With a value it is a Picker (the choice in a `raised` well, a chevron at the right); without, a Button with a small chevron, or an icon button.",
     "A press opens the Menu under it, lined up with its start (or end); a choice, Escape or a press outside (a click or a right click) closes it and gives the focus back to the button.",
     "With a value it is cut with an ellipsis as a Picker is, and its tooltip gives the value whole.",
     "It carries `aria-haspopup=\"menu\"` and `aria-expanded`. Down or Enter opens it with the focus on the first item.",
     "Round A (item 15): screens no longer open a Picker and a Menu by hand (Review's names, the Batches bar)."])

add("Picker", "Inputs", 120, [
    ("value", "string", "The current choice."),
    ("label", "string", "Shown before the value in `mute`, such as `Sort`."),
    ("fill", "boolean", "Stretch to the width of the container."),
    ("size", "'md' | 'lg'", "32 or 40px tall."),
    ("mono", "boolean", "Set the value in mono type, for paths."),
    ("expanded", "boolean", "It opens a menu, and whether that is open: `aria-haspopup=\"menu\"` and `aria-expanded`. Leave out for a chooser that opens a dialog (a form's folder or file field, the folder dialog), which carries neither."),
    ("title", "string", "Tooltip. Default the value, so a value cut with an ellipsis can be read whole."),
    ("disabled", "boolean", "Nothing to open now, such as a form's field the extension turned off or a chooser the place lacks: natively disabled, its value and chevron in `mute`."),
    ("placeholder", "string", "Said in `mute` while there is no value, never in mono: `Choose a folder`, an extension's folder or file field not yet filled (board 205)."),
    ("onClick", "() => void", "Opens what it chooses from."),
], """col(row(h(A.Picker,{value:'Newest first'}),h(A.Picker,{label:'Sort',value:'Name, A to Z'})),h('div',{style:{width:320}},h(A.Picker,{fill:true,value:'WD tagger, large'})),h('div',{style:{width:260,display:'flex'}},h(A.Picker,{label:'Folder',mono:true,value:'D:/Refs/Characters/aemeath/turnarounds/2024'})),h('div',{style:{width:260,display:'flex'}},h(A.Picker,{fill:true,mono:true,placeholder:'Choose a folder'})))""",
    "The look of a button that shows the current choice. To open a Menu from it, use MenuButton with a `value`.",
    ["A `raised` well, 32px tall, with a chevron at the right.",
     "Round 4: it never grows past its container: a long value (a path, a model's name) is cut with an ellipsis, the label and the chevron stay, and the tooltip gives the value whole. A screen does not restyle it for that.",
     "It shows the choice in words. Use SegmentedControl when there are four choices or fewer and room to show them all.",
     "Round A: a Picker that opens a Menu is a MenuButton; a Picker alone is for what opens something else, such as a folder dialog.",
     "An extension's folder or file field is a Field whose `control` is a fill Picker: the path in mono once chosen, the `placeholder` in `mute` before; it opens the Chooser in a Dialog (board 205)."])

add("JobCard", "Feedback", 420, [
    ("name", "string", "The kind of work in words: `Thumbnails and embedded metadata`, `Tags with PixAI tagger v0.9`."),
    ("detail", "string", "A few words beside the name, in `mute`, such as the role a model holds."),
    ("state", "'working' | 'waiting' | 'held' | 'paused' | 'failed' | 'idle'", "Sets the Status's tone and icon and the bar's tone. Default `idle`."),
    ("status", "string", "The state in words: `Working`, `Waiting for image similarity`, `Held: another program is using the graphics card`, `Paused by you`, `Up to date`."),
    ("reason", "string", "The Status's detail, in `mute`: since when, or until when."),
    ("count", "string", "At the right in count type: `380 of 2,410`, `Last finished 12:40`."),
    ("value", "number", "How far, from 0 to max; the bar is drawn while it has both and is not idle or failed."),
    ("max", "number", ""),
    ("now", "string", "What the work is doing now, in `mute`: the folder, the batch."),
    ("actions", "UiAction[]", "Its own buttons at the right of the name, small: the pause toggle (`Pause` or `Resume`), `Run now`, `9 failed`. At most three, each `{label, onClick, variant?, icon?, pressed?, title?, keys?}` (UiAction, as Toast's); `variant`, `pressed` and `title` as Button, default `quiet`."),
    ("children", "ReactNode", "A line under it: what failed, what happens next; on a failed card in `danger`."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:8,maxWidth:560}},h(A.JobCard,{name:'Thumbnails and embedded metadata',state:'working',status:'Working',count:'380 of 2,410',value:380,max:2410,now:'Files found in D:\\\\Refs\\\\Armor; what is on screen comes first',actions:[{label:'Pause',icon:'pause',pressed:false,title:'Keeps new work of this kind from starting until you resume it'},{label:'9 failed',variant:'danger'}]}),h(A.JobCard,{name:'Tags with PixAI tagger v0.9',detail:'Tags',state:'held',status:'Held: another program is using the graphics card',reason:'since 12:31',count:'31,960 of 150,000',value:31960,max:150000,actions:[{label:'Run now'}]}),h(A.JobCard,{name:'Look-alike groups',state:'paused',status:'Paused by you',reason:'since 09:40',count:'Last finished 08:55',actions:[{label:'Resume',icon:'play',pressed:true,title:'Lets this kind of work start again'}]}),h(A.JobCard,{name:'Thumbnails and embedded metadata',state:'idle',status:'Up to date',count:'Last finished 09:20',actions:[{label:'Pause',icon:'pause',pressed:false,title:'Keeps new work of this kind from starting until you resume it'}]}),h(A.JobCard,{name:'Search index',state:'failed',status:'Stopped: library.db cannot be written',actions:[{label:'Try again'}]},'The drive of the data folder is full. Browsing still works.'),h(A.JobCard,{name:'Library check',state:'idle',status:'Passed',count:'Last finished 09:13'}))""",
    "One kind of background work on the Queue: what it is, its state as a Status, how far, what it does now, and its own buttons.",
    ["A `raised` card, `radius-md`, like a DownloadRow: the name in the strong body weight, a few words in `mute` beside it, the buttons at the right.",
     "Under the name the state as a Status: `ok` working, `idle` waiting or up to date, `warn` held by the machine, `warn` with the pause icon when paused by the owner, `danger` with the alert icon when it failed. The Status's detail says since or until when; the count sits at the right in count type, and a long one wraps there rather than past the card.",
     "A bar while there is a total and the work is not idle or failed: `accent` while it works, `warn` while it waits, is held or is paused.",
     "Paused by the owner and failed stand out with a 3px bar at the left, `warn` or `danger`; the words still say why.",
     "At most three small buttons, the card's own: the pause toggle or Run now, the failed count, Open. The Queue's one primary button is in its summary; a card's button is primary only while it is the one thing to do.",
     "The pause toggle is one Button in one place, with `pressed`: `Pause` with the pause icon while the kind can run (working, waiting or up to date; on an up-to-date card it keeps new files from being processed, and its title says so), `Resume` with the play icon, pressed, while it is paused by the owner. Same size and variant in both states, so nothing moves; it reads as a toggle (`aria-pressed`) and works by keyboard as any button. A held card has Run now in its place, a failed card its way out.",
     "The words are the screen's: the card writes no text of its own.",
     "Round 4: its actions are UiActions, the shape Toast takes too."])

add("MediumBadge", "Content", 190, [
    ("children", "ReactNode", "The medium's group in a word: `Photo`, `Art`, `AI-generated`, `Screenshot`."),
    ("state", "'confirmed' | 'suggested'", "Confirmed by a person (filled) or only suggested by a model (dashed). Default `confirmed`."),
    ("confidence", "number", "0 to 100; shown on a suggested one."),
    ("stateLabel", "string", "The state in words, for the tooltip and screen readers: `confirmed`, `suggested`."),
    ("title", "string", "Tooltip; default the medium and the state."),
], """col(row(h(A.MediumBadge,null,'Photo'),h(A.MediumBadge,null,'Art'),h(A.MediumBadge,null,'AI-generated'),h(A.MediumBadge,null,'Screenshot')),row(h(A.MediumBadge,{state:'suggested'},'Photo'),h(A.MediumBadge,{state:'suggested',confidence:84},'Art'),h(A.MediumBadge,{state:'suggested'},'AI-generated')),h('div',{style:{display:'grid',gridTemplateColumns:'repeat(4,120px)',gap:12}},h(A.GridTile,{tone:'var(--thumb-cool)',medium:'Photo'}),h(A.GridTile,{tone:'var(--thumb-warm)',medium:'Art',mediumState:'suggested'}),h(A.GridTile,{tone:'var(--thumb-cool)',medium:'AI-generated',badge:'GIF'}),h(A.GridTile,{tone:'var(--thumb-warm)'})))""",
    "What a file is, in one word, on its tile or in its panel: Photo, Art, AI-generated or Screenshot.",
    ["18px, 11px text, 4px corners: a `chip` fill in a panel, a `panel` fill on a tile so it reads over any picture.",
     "Confirmed by a person: filled, `text` colour. Only suggested by a model: a dashed `mute` outline, as a suggested Chip is.",
     "On a GridTile it sits in the top right corner (`medium` prop); the format badge keeps the bottom left and the corner control the bottom right.",
     "A file with no medium yet shows none. Art covers illustration, sketch, 3D render and pixel art; the badge says the group, the panel says the tag.",
     "Which tiles show it follows Settings › Tags for the medium kind: none, confirmed only, or suggested too."])

add("SourceChip", "Content", 200, [
    ("source", "'filename' | 'metadata' | 'sidecar' | 'origin' | 'tagger' | 'description' | 'examples' | 'image' | 'caption' | 'hand' | 'other'", "Where it came from; sets the icon. `image` and `caption` are the two sources of a search by meaning: the picture itself and its description."),
    ("label", "string", "The source in words: `File name`, `Metadata`, `Sidecar .txt`, `Download record`, `Tagger`, `Image model (SigLIP)`. Left out on a tile of a search by meaning: the icon and the score stand alone, and `title` says the words (board 86)."),
    ("detail", "string", "What more it says, in `mute`: the model's name, `description`, `your examples`, the site."),
    ("score", "string", "Its own score, such as `92%`."),
    ("title", "string", "Tooltip: the whole evidence in a line."),
    ("onClick", "() => void", "Makes it a button, such as one that opens Why."),
], """col(row(h(A.SourceChip,{source:'filename',label:'File name'}),h(A.SourceChip,{source:'metadata',label:'Metadata',detail:'XMP keyword'}),h(A.SourceChip,{source:'sidecar',label:'Sidecar .txt'}),h(A.SourceChip,{source:'origin',label:'Download record',detail:'Danbooru'})),row(h(A.SourceChip,{source:'tagger',label:'Tagger',detail:'PixAI v0.9',score:'92%'}),h(A.SourceChip,{source:'description',label:'Image model (SigLIP)',detail:'description',score:'71%'}),h(A.SourceChip,{source:'examples',label:'Image model (SigLIP)',detail:'your examples',score:'88%'})),row(h(A.SourceChip,{source:'image',label:'By the picture',score:'84%'}),h(A.SourceChip,{source:'caption',label:'By the description',score:'71%'})),row(h(A.Chip,{variant:'suggested',confidence:92},'hatsune miku'),h(A.SourceChip,{source:'tagger',label:'Tagger',detail:'PixAI v0.9'}),h(A.SourceChip,{source:'sidecar',label:'Sidecar .txt'})))""",
    "Where a suggestion came from, beside it: the source in words, the model or the format, and that source's own score.",
    ["20px, `raised`, 4px corners, 12px text: the source in `text`, the rest in `mute`, the score in mono. A stroke icon at the left: a page for a file name or a sidecar, a box for metadata, a download for an origin, a sparkle for a tagger, an eye for the image model; in a search by meaning, a picture for the picture's own source and a book for the descriptions' source.",
     "Not a tag: it is never filled or dashed, so it never reads as one. It follows the suggestion it explains.",
     "One chip per source; a suggestion found three ways has three. The words come from the evidence: the image model is named with the embedding model's name, and says whether it matched the tag's description or the owner's examples.",
     "The same words split the Found from filter in Review.",
     "The book also stands for the description model in Review: `Description model (Qwen3.5-2B)` with `checked` when it looked at the picture with a tag's description, or `new name read` when it read a new name as a tag (board 92).",
     "The words are the screen's: the chip writes no text of its own."])

add("DropTarget", "Feedback", 330, [
    ("over", "boolean", "Something it takes is held over it: the dashed outline in `text`. The screen sets it from the drag (in the app, Wails' `file-drop-target-active` class means the same)."),
    ("edge", "'inside' | 'outside' | 'area'", "`inside` (default): the outline 2px inside the edge, for rows, tiles, tabs, a tree line, a sidebar section, so a scrolling box does not cut it. `outside`: 2px beyond the edge, for a field or a button whose own edge must stay seen (the search field). `area`: a box that waits for a drop, dashed in `line`, then in `text` while something is over it (the image search's popover)."),
    ("veil", "string", "What the drop does, in the `title` type, on a veil over the target while `over`, such as `Copy 14 items to Characters`: for a large target, the open folder."),
    ("how", "string", "A line under the veil's words, in `mute`, such as `Hold Shift to move them instead`."),
    ("as", "'div' | 'span' | 'main'", "The element. Default `div`; `main` for the open folder, the window's main landmark."),
    ("onDragEnter", "(event) => void", ""),
    ("onDragOver", "(event) => void", ""),
    ("onDragLeave", "(event) => void", ""),
    ("onDrop", "(event) => void", ""),
    ("children", "ReactNode", "What takes the drop."),
], """col(row(h(A.FolderTile,{name:'Characters',count:'1,204',className:'ap-drop is-over'}),h(A.Tabs,{items:[{value:'a',label:'Armor'},{value:'c',label:'Characters',over:true}],value:'a'}),h(A.DropTarget,{over:true,edge:'outside'},h(A.Field,{search:true,placeholder:'Search names, tags and text'}))),h('div',{style:{width:228,display:'flex',flexDirection:'column'}},h(A.SidebarRow,{icon:'star',tint:'warm',label:'Poses to study'}),h('div',{className:'ap-drop-line'}),h(A.SidebarRow,{icon:'palette',tint:'cool',label:'Colour keys'})),row(h(A.DropTarget,{edge:'area'},h(A.Icon,{name:'find-similar',size:24}),h('strong',null,'Drop an image here, or paste one')),h(A.DropTarget,{edge:'area',over:true},h(A.Icon,{name:'find-similar',size:24}),h('strong',null,'Drop an image here, or paste one'))),h('div',{style:{width:420,height:110}},h(A.DropTarget,{over:true,veil:'Copy 14 items to Characters',how:'Hold Shift to move them instead',as:'div'},h('div',{style:{height:110,borderRadius:8,background:'var(--raised)'}}))))""",
    "Where a drag can be let go: a dashed outline in `text` while something it takes is over it. One look for every drop.",
    ["A drop target is a state, not a box of its own: the element keeps its look and gains the dashed 2px outline in `text` while a drag it would take is over it. Nothing changes while a drag it would refuse is over it; the label by the pointer says why (DragHint, board 23).",
     "`inside` for anything in a list or a strip (a folder tile, a row, a tab, a tree line, a sidebar section): the outline lies within the edge, where a scrolling box cannot cut it. `outside` for a field or a button: 2px beyond the edge, so its own edge stays seen.",
     "`area` is a box that waits for a drop, dashed in `line` while nothing is over it and in `text` while something is: the image search's popover (board 72). It is the one dashed box that shows before a drag.",
     "`veil`: on a large target, the open folder, a veil of `panel` at 80% says what the drop does and how to change it, in the middle (board 23).",
     "In an ordered list (the pins, a collection's own order) the place the drop goes is a 2px `accent` line between the rows, `ap-drop-line`.",
     "Any element can take the state with the classes `ap-drop` and `is-over` (`ap-drop--outside` beside them for a field); a Disclosure takes it with `drop`. A view never draws its own dashed outline.",
     "Dashed in `line` still means suggested or pending (a chip, a badge); dashed in `text` means a drop. The two never meet on one element.",
     "The words are the screen's: the target writes no text of its own."])

add("DragHint", "Feedback", 200, [
    ("what", "string", "What the drop there does, in a whole sentence with the count: `Tag 14 files Yae Miko`, `Copy 3 items to Characters`; over a place that will not take the drag, why: `These files are not in the library`."),
    ("how", "string", "A line under it in `mute`: the key that changes the drop (`Hold Shift to move them instead`), what is left out and why (`2 are not in the library and are left as they are`), or what to do (`Copy them into a library folder first`)."),
    ("x", "number", "Where the pointer is, in the window's pixels: the label follows it, 16px right of and below it, fixed over everything (`layer-drag`). Leave out with `y` for a still board: drawn in place."),
    ("y", "number", ""),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:12,alignItems:'flex-start'}},h(A.DragHint,{what:'Tag 14 files Yae Miko',how:'Ctrl+Z undoes it'}),h(A.DragHint,{what:'Tag 3 of 5 files Yae Miko',how:'2 are not in the library and are left as they are'}),h(A.DragHint,{what:'Move 2 items to Characters',how:'Hold Ctrl to copy instead'}),h(A.DragHint,{what:'These files are not in the library',how:'Copy them into a library folder first'}))""",
    "The label by the pointer while something is dragged: what the drop there does, and the key that changes it or why some are left out. One label for every drag.",
    ["Every drag says what a drop would do by the pointer, with this one label: onto a folder, a tab, the pins, a collection, the search field, a tag, a medium (boards 23, 34, 72, 104). A view never draws its own.",
     "The first line is a whole sentence with the count, in the strong weight; the second, in `mute`, is the key that turns the drop into the other one, or which are left out and why. Both come from the screen: it writes no text of its own.",
     "Over a place that will not take the drag it says why, and the place gains no outline (DropTarget); the pointer shows no drop.",
     "It floats: `panel` with the `shadow-float` elevation, `radius-md`, 16px right of and below the pointer, over everything (`layer-drag`), never in the way of a press (`pointer-events: none`).",
     "Over the open folder, which takes the veil (DropTarget `veil`), the label is not drawn: the veil says it."])

add("TabState", "Feedback", 420, [
    ("state", "'loading' | 'empty' | 'needs'", "`loading`: the content is on its way. `empty`: there is nothing to show yet, and why. `needs`: the tab needs something first, a model, a supported graphics card or a switch in Settings. Default `loading`."),
    ("title", "string", "One sentence: `Loading the duplicate groups…`, `No duplicates found`, `Look-alike groups need the image similarity model`."),
    ("children", "ReactNode", "Empty and needs: what to do about it, in `mute`."),
    ("icon", "IconName", "Empty: the tab's own icon (`images`, `layers`, `tag`). Needs: `lock`, always; leave it out."),
    ("action", "string", "The one button: `Open Models`, `Open Settings`, `Clear the filter`."),
    ("onAction", "() => void", ""),
], """h('div',{style:{display:'grid',gridTemplateColumns:'repeat(3, minmax(0, 1fr))',gap:8}},h(A.TabState,{state:'loading',title:'Loading the duplicate groups…'}),h(A.TabState,{state:'empty',icon:'images',title:'No duplicates found'},'Exact copies and near copies show here as the library is read.'),h(A.TabState,{state:'needs',title:'Look-alike groups need the image similarity model',action:'Open Models'},'Download it in Models; groups appear once your images are read.'))""",
    "What a tool tab shows in place of its content: loading, nothing yet, or what it needs first. One look and one place in every tab.",
    ["One component for the three states every tool tab has: Duplicates, Look-alikes, Review, Find images for a tag, Find similar, Models, About, Licences, Storage (board 75). A tab never writes its own `hint` paragraph or its own empty state.",
     "It stands where the content would be, under the tab's heading and its bar, centred, 48px below them; the heading and the bar stay, so the tab does not jump when the content comes.",
     "`loading` is a Status in `idle`: `Loading …` and what, with the ellipsis. It shows only once the load has taken 300 ms, so a quick load does not flash.",
     "`empty` is a plain EmptyState with the tab's icon: what is the case, then what makes it fill. A filter that matched nothing has the action that clears it.",
     "`needs` is the same with the `lock` icon and never a tone: a missing model is not a failure. The title names the tab and what it needs, in one wording everywhere: `{What} needs the image similarity model`, the body `Download it in Models; {what} appear once your images are read.`, the action `Open Models`. Without a supported graphics card: `{What} needs a supported NVIDIA graphics card`, no action.",
     "Where only a part of a screen needs the model (the browser's Search by a sentence, a tile's Find similar), the Banner (info) or the disabled control's tooltip says it in the same words.",
     "A load that failed is LoadFailed, not a TabState."])

add("LoadFailed", "Feedback", 170, [
    ("title", "string", "What could not be loaded, as a lead-in: `The licences could not be loaded.`"),
    ("children", "ReactNode", "Why, in the error's words: `The data folder cannot be read.`"),
    ("action", "string", "The one button: `Try again`, where trying again can help."),
    ("onAction", "() => void", ""),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:8,maxWidth:560}},h(A.LoadFailed,{title:'The licences could not be loaded.',action:'Try again'},'The data folder cannot be read.'),h(A.LoadFailed,{title:'The models could not be checked.',action:'Try again'},'The image engine is not running.'))""",
    "A tab's content could not be loaded: one `danger` Banner with what, why and Try again. The same in every tab.",
    ["A Banner in `danger` (the 3px bar at the left), `role=alert`: a load that failed is a failure, never `warn` (`warn` is paused, held or needs a look).",
     "In place of the content when nothing was loaded, under the tab's heading where a TabState would be; above the content when only a reload failed, so what was shown stays.",
     "The lead-in says what could not be loaded, the words after it why, in the error's own words (Go sends a code; the screen words it). One button, Try again, where trying again can help; a file the app cannot open has none.",
     "One look in every tab: Models, About, Licences, Storage, Duplicates, Look-alikes, Review, Find images for a tag, Find similar (board 75)."])

add("Swatch", "Content", 200, [
    ("color", "string", "The colour as `#rrggbb`. Leave out for no colour: a dashed empty square."),
    ("size", "'xs' | 'sm' | 'md' | 'lg'", "12, 20, 28 or 40px. `xs` sits in a Chip, `sm` in a row of text, `md` in the viewer's panel, `lg` in the picker's grid. Default `md`."),
    ("label", "string", "Beside it in mono: the hex code, as `#b3402a`."),
    ("share", "string", "After the label in `mute`: how much of the image it covers, formatted by the screen: `34%`."),
    ("selected", "boolean", "Picked: a check on the colour, in `panel` or `text`, whichever reads on it. Makes a pressable swatch a toggle (`aria-pressed`)."),
    ("onClick", "() => void", "Makes it a button: search by the colour, or pick it."),
    ("title", "string", "Tooltip: what a press does, `Search by #b3402a`."),
    ("aria-label", "string", "Names it when it has no label."),
], """col(row(h(A.Swatch,{color:'#b3402a',size:'xs'}),h(A.Swatch,{color:'#b3402a',size:'sm'}),h(A.Swatch,{color:'#b3402a'}),h(A.Swatch,{color:'#b3402a',size:'lg'}),h(A.Swatch,{color:'#f4f1ea',size:'lg'}),h(A.Swatch,{size:'lg','aria-label':'No colour'})),row(h(A.Swatch,{color:'#b3402a',label:'#b3402a',share:'34%',onClick:function(){},title:'Search by #b3402a'}),h(A.Swatch,{color:'#e9d8b4',label:'#e9d8b4',share:'27%',onClick:function(){}}),h(A.Swatch,{color:'#2f3b4a',label:'#2f3b4a',share:'18%',onClick:function(){}})),row(h(A.Swatch,{color:'#b3402a',size:'lg',selected:true,onClick:function(){},'aria-label':'#b3402a'}),h(A.Swatch,{color:'#f4f1ea',size:'lg',selected:true,onClick:function(){},'aria-label':'#f4f1ea'}),h(A.Swatch,{color:'#2f6f8f',size:'lg',selected:false,onClick:function(){},'aria-label':'#2f6f8f'})))""",
    "One colour: a square of it, and when given its hex code and how much of the image it covers. The one way the app shows a colour.",
    ["A square with a fine edge in the text colour at 22%, so white and near-white still show on a panel. 12, 20, 28 or 40px; the corners follow the size.",
     "The colour is the file's own, never a token: the one place a view sets a colour from data.",
     "With `label` and `share`, both in mono after the square: the hex code in `text`, the share in `mute`. The screen formats the share (format module).",
     "Pressable with `onClick`: hover is a `raised` fill around it, focus the `ring`. In the viewer a press searches by the colour; in the picker it picks it.",
     "Picked (`selected`): a check on the colour in `panel` or `text`, whichever has more contrast with it; never a ring, which is focus.",
     "No colour (`color` left out): a dashed `mute` square, for a palette with no colour.",
     "In a Chip through `swatch` (size `xs`), in a Menu item through `swatch` (size `sm`, the label as its code); a whole palette as one bar is PaletteStrip."])

add("PaletteStrip", "Content", 150, [
    ("colors", "{hex, share, title?}[]", "The palette, largest share first. `share` in any unit (the API's thousandths); each band is as wide as its share, 4px at least. Empty: a dashed bar, no colour."),
    ("size", "'sm' | 'md'", "8 or 24px tall. `sm` under a tile, `md` in a panel or a heading. Default `md`."),
    ("selected", "string", "The hex of the band picked: a `panel` and `accent` edge inside it."),
    ("onPick", "(hex: string) => void", "Makes each band a button: search by that colour."),
    ("aria-label", "string", "What the palette is: `Palette of dusk_patrol.png`."),
], """col(h('div',{style:{width:320}},h(A.PaletteStrip,{'aria-label':'Palette',colors:[{hex:'#b3402a',share:340,title:'#b3402a · 34%'},{hex:'#e9d8b4',share:270,title:'#e9d8b4 · 27%'},{hex:'#2f3b4a',share:180,title:'#2f3b4a · 18%'},{hex:'#7a8f6a',share:130,title:'#7a8f6a · 13%'},{hex:'#f4f1ea',share:80,title:'#f4f1ea · 8%'}],onPick:function(){},selected:'#2f3b4a'})),h('div',{style:{width:160}},h(A.PaletteStrip,{size:'sm',colors:[{hex:'#4f5d72',share:520},{hex:'#c9d4de',share:300},{hex:'#151515',share:180}]})),h('div',{style:{width:160}},h(A.PaletteStrip,{size:'sm',colors:[]})))""",
    "A palette as one bar: each colour as wide as the share of the image it covers. A band can be pressed to search by its colour.",
    ["24px in a panel or a heading, 8px under a tile. A 1px `line` edge and 1px `line` gaps between the bands, so neighbours alike and white stay apart.",
     "Each band's tooltip is its hex and share (`#b3402a · 34%`), given by the screen in `title`.",
     "With `onPick` every band is a button: a press searches by its colour, as a Swatch's does; focus is the inset ring. The band of the colour searched by is `selected`.",
     "No colours: a dashed `mute` bar, the same as the empty Swatch.",
     "A part of Palette: a screen shows a picture's palette through Palette (the strip and the codes, or the strip alone under a tile), not through a PaletteStrip of its own."])

add("Palette", "Content", 230, [
    ("colors", "{hex, share, shareText?, title?}[]", "The palette, largest share first, at most five. `share` sizes the band (any unit, the API's thousandths); `shareText` is the share as the screen formatted it (`34%`), shown beside the code; `title` is the band's and the swatch's tooltip."),
    ("size", "'sm' | 'md'", "`md` (default): the 24px strip and the codes under it, where the palette is the subject: the viewer's Colours, the head of Like this palette's tab. `sm`: the 8px strip alone, where it explains a result: under a tile."),
    ("selected", "string", "The hex of the colour searched by: its band marked, as PaletteStrip's `selected`."),
    ("onPick", "(hex: string) => void", "Makes each band and each code a button: search by that colour."),
    ("onMenu", "(hex: string, event: MouseEvent) => void", "A right click, the menu key or Shift+F10 on a code: the colour's menu (search by it, copy its code)."),
    ("empty", "string", "No colours: the sentence under the dashed strip, such as why there are none. `md` only."),
    ("aria-label", "string", "What the palette is: `Palette of dusk_patrol.png`."),
], """col(h('div',{style:{width:380}},h(A.Palette,{'aria-label':'Palette of ember_valley_study.jpg',onPick:function(){},onMenu:function(){},colors:[{hex:'#e9d8b4',share:340,shareText:'34%',title:'#e9d8b4 · 34%. Search by it'},{hex:'#2f3b4a',share:230,shareText:'23%',title:'#2f3b4a · 23%. Search by it'},{hex:'#7a8f6a',share:200,shareText:'20%',title:'#7a8f6a · 20%. Search by it'},{hex:'#f4f1ea',share:140,shareText:'14%',title:'#f4f1ea · 14%. Search by it'},{hex:'#b3402a',share:90,shareText:'9%',title:'#b3402a · 9%. Search by it'}]})),h('div',{style:{width:160}},h(A.Palette,{size:'sm','aria-label':'Palette of dusk_patrol.png',selected:'#2f3b4a',colors:[{hex:'#4f5d72',share:520},{hex:'#2f3b4a',share:300},{hex:'#151515',share:180}]})),h('div',{style:{width:380}},h(A.Palette,{colors:[],'aria-label':'No colours',empty:'No colours to show: the image is transparent, or its thumbnail could not be read.'})))""",
    "A picture's palette: the one way the app shows one. The strip at a glance, and where the palette is the subject, each colour's code and share under it.",
    ["Built from PaletteStrip and Swatch; a view shows a picture's palette only through Palette. A single colour (a chip, the picker, a menu item) stays a Swatch.",
     "`md` where the palette is the subject: the viewer's Colours and the head of Like this palette's tab. The 24px strip, then the codes in one wrapping line, each a `sm` Swatch with its hex and share, in the strip's order.",
     "`sm` where it explains a result: under a tile, while a colour is searched or palettes are compared. The 8px strip alone, the colour searched by marked (`selected`).",
     "With `onPick`, a press on a band or on a code searches by its colour (Enter on the focused one); with `onMenu`, a code's right click opens the colour's menu. Ctrl+C on a focused code copies it, which the screen handles.",
     "No colours: the dashed strip and, at `md`, the `empty` sentence in `mute` under it.",
     "It carries no action of its own: Like this palette sits with Find similar (the viewer's bar, every picture's menu, Shift+C), never on a Palette or its heading."])

add("InlineError", "Feedback", 130, [
    ("children", "ReactNode", "What failed and, when it helps, what still works, as the screen's text (`errorText`). Nothing is drawn without it."),
    ("action", "string", "Label of one small plain button after the words, such as `Try again`."),
    ("onAction", "() => void", ""),
], """col(h('div',{style:{display:'flex',flexDirection:'column',gap:8,width:420,padding:16,borderRadius:10,boxShadow:'0 0 0 1px var(--line)'}},h('span',{style:{fontWeight:600}},'Import from a folder'),h('span',{style:{color:'var(--mute)'}},'D:\\\\refs\\\\poses'),h(A.InlineError,null,'The folder could not be read: access is denied.')),h(A.InlineError,{action:'Try again'},'The licence could not be saved. Nothing was downloaded.'))""",
    "A failure of a form or a dialog as a whole, said under it where its buttons are.",
    ["The `alert` icon in `danger` and the words in `text`, one line or a few, with `role=\"alert\"` so they are read at once.",
     "Where a failure goes: one field's is that Field's `error`; a form's or a dialog's (Import from a folder, the import, a model's licence, the start-up) is an InlineError above its buttons; a whole panel's or tab's is a `danger` Banner or LoadFailed. Never a `warn` line: a failure is `danger` (LoadFailed).",
     "Say what failed and what still works, as a sentence from the catalogue; the words are the screen's.",
     "It goes when the owner acts again; a screen never keeps an old failure beside a new answer.",
     "Replaces `folder-import__error`, `exchange__error`, `models__danger` and the failures drawn as `startup__note` (board 100)."])

add("KeyHints", "Content", 150, [
    ("items", "{keys: string[], text: string, chord?: boolean}[]", "The keys, each with what it does. `keys` are the key names as the screen writes them (`Ctrl`, `Shift`, `Up`): one Badge each, side by side, for a chord or a choice of keys. `chord`: in `table`, the keys are pressed together (`Ctrl` `A`), so no `or` stands between them."),
    ("layout", "'row' | 'column' | 'table'", "`row` (default): one wrapping line under a list or a review, `space-4` between hints. `column`: one hint under another, beside the thing they act on (a face being drawn, the viewer opened from Review); never a list of a whole screen's keys at a panel's foot (board 222): a control's key is in its own tooltip or menu, the rest in the keyboard help. `table`: one row per hint, what it does at the left in `text`, its keys at the right, a `raised` hair line under each: the keyboard help (board 13) and Settings › Keyboard (board 216) list keys with it."),
    ("or", "string", "In `table`, the word between two keys that each do it (`or`, from the catalogue): `Left or Right`. A chord's keys stand side by side without it."),
    ("aria-label", "string", "Names the list, such as `Keys`."),
], """col(h(A.KeyHints,{'aria-label':'Keys',items:[{keys:['Y'],text:'Accept'},{keys:['N'],text:'Reject'},{keys:['Space'],text:'Pick or unpick'},{keys:['Up','Down'],text:'Another group'}]}),h(A.KeyHints,{layout:'column','aria-label':'Keys',items:[{keys:['Left','Right'],text:'Previous or next file'},{keys:['Space'],text:'Full screen'},{keys:['Esc'],text:'Back to the folder'}]}),h('div',{style:{width:360}},h(A.KeyHints,{layout:'table',or:'or','aria-label':'Viewer',items:[{keys:['Left','Right'],text:'Previous or next picture'},{keys:['F','0'],text:'Fit'},{keys:['Ctrl','A'],text:'Tick all',chord:true},{keys:['P'],text:'Faces on the picture on, off'}]})))""",
    "The keys a screen answers to, each a key Badge and what it does.",
    ["Each hint: the key Badges (one per key of a chord or of a choice, `space-1` apart), then the words in `mute`, `space-2` after them.",
     "A row wraps, `space-4` between hints; a column stacks them `space-1` apart. No other spacing: a screen places the whole strip, never a hint.",
     "Key names come from one family of the catalogue (`key.name.*`), so `Enter`, `Space`, `Up` are written once.",
     "Replaces `KeyHint` in ReviewGroup, the inline Badge-and-text of Batches and the viewer's panel, and their containers `review__keys`, `batches__keys`, `viewer__keys` (board 100).",
     "`table` is the one row of a key and what it does wherever keys are listed rather than hinted: the ? overlay's groups and Settings › Keyboard share it, the words first, so the eye runs down what it does and the keys stand at the right, each row on its own: a row with long or several keys wraps them and squeezes no other row's words; never a label far from its key (board 216)."])

add("ReorderList", "Content", 240, [
    ("items", "{key, label, icon?, face?, tint?, count?, alert?, note?, title?, current?, pressed?, muted?, drop?, end?}[]", "The rows in the owner's order: the label (a name the user owns, as it is), an Icon before it, or in its place `face`, a round 20px FaceCutout: a tag's picture, the face a person is recognised by, or with only an `icon` that icon in the same 20px, so the names line up (`{src?, place?, turn?, icon?}`, board 230). The Icon is in `mute`, or in the slate or clay the owner gave a pin (`tint`: `cool`, `warm`), a count after it (`alert`: as something that needs attention, an alert Badge, as SidebarRow's), a short `note` at the right (Not found), a tooltip. `current`: the place the owner is in, drawn as a sidebar's current row with `aria-current`; `pressed`: a filter turned on, such as a tag or a site of the sidebar, drawn the same with `aria-pressed`; `muted`: cannot be opened now. `drop`: the row also takes a drop, as a DropTarget (`{over, files, onDragOver, onDragLeave, onDrop}`): a collection takes files, a tag tags them (board 104); a row of the list dragged over it is never that drop. `end`: one small control of the row's own after the press and before the cross, such as a MenuButton (`xs`, `plain`) with how a part opens (Settings › Viewer panel and Settings › Sidebar, boards 102 and 103)."),
    ("onMove", "(key, to: number) => void", "A drop or Ctrl+Shift+Up or Down: the row `key` goes to position `to`. The screen stores the order; the list draws it. Without it the rows are not dragged (`is-fixed`): a list in an order kept elsewhere, such as the most used tags after the chosen ones."),
    ("onPress", "(key, event) => void", "A click, Enter or Space on a row, such as opening a pin."),
    ("onContextMenu", "(key, event) => void", "A right click on a row, for its menu (a pin's)."),
    ("onMiddleClick", "(key) => void", "A middle click on a row, such as opening a pin in a new tab."),
    ("onRemove", "(key) => void", "Adds a small cross at the end of each row, such as Stop showing first."),
    ("removeLabel", "string", "Names a row's cross, with `{name}` in it. Default `Remove {name}`."),
    ("moveHint", "string", "How to move a row from the keyboard, in `mute` under the list and as each row's description, such as `Drag, or Ctrl+Shift+Up and Down, to order`."),
    ("empty", "string", "One line in `mute` when there are no rows."),
    ("dropAt", "number", "Where the drop line is when the screen says, for a drag from outside the list (the app's items or Explorer's files over the pins) or a still board: before the row at that position; the length for after the last. A drag of a row within the list draws its own."),
    ("dragging", "string | number", "The key of the row being dragged, for a still board: drawn at `opacity-cut`."),
    ("aria-label", "string", "Names the list."),
], """row(h('div',{style:{width:260}},h(A.ReorderList,{'aria-label':'Shown first',items:[{key:1,icon:'mask',label:'Yae Miko',count:'1,947'},{key:2,icon:'pencil',label:'zeronis',count:'83'},{key:3,icon:'pencil',label:'cutesexyrobutts',count:'79'},{key:4,icon:'target',label:'cosplay',count:'460'}],dropAt:1,dragging:3,onRemove:function(){},removeLabel:'Stop showing {name} first',moveHint:'Drag, or Ctrl+Shift+Up and Down, to order'})),h('div',{style:{width:300}},h(A.ReorderList,{'aria-label':'Parts of the panel',items:[{key:'file',label:'File',end:h(A.MenuButton,{size:'xs',variant:'plain',label:'Open',items:[{label:'Open at first',value:'open'},{label:'Folded at first',value:'folded'}]})},{key:'source',label:'Source',end:h(A.MenuButton,{size:'xs',variant:'plain',label:'Folded',items:[{label:'Open at first',value:'open'},{label:'Folded at first',value:'folded'}]})}],onRemove:function(){},removeLabel:'Hide {name}',moveHint:'Drag, or Ctrl+Shift+Up and Down, to order'})),h('div',{style:{width:260}},h(A.ReorderList,{'aria-label':'Tags shown first',items:[{key:1,label:'horse',count:'19',pressed:true,face:{tone:'var(--thumb-warm)'}},{key:2,label:'Dora Wheeler',count:'3',face:{tone:'var(--thumb-cool)'}},{key:3,label:'still life',count:'12',face:{icon:'tag'}}]})),h('div',{style:{width:260}},h(A.ReorderList,{'aria-label':'Pinned',items:[],empty:'Nothing chosen yet.'})),h('div',{style:{width:260}},h(A.ReorderList,{'aria-label':'To sort out',onMove:function(){},items:[{key:'missing',icon:'file',label:'Missing files',count:'3',alert:true},{key:'review',icon:'tag',label:'To review',count:'1,204',pressed:true},{key:'dupes',icon:'images',label:'Duplicates',count:'38',drop:{over:true}}]})))""",
    "A list the owner puts in order, by dragging or from the keyboard.",
    ["Rows `row` tall, 1px apart as a rail's; `raised` under the pointer. Each row is one press: the Icon in `mute` (or the pin's tint), the label, a note, the count in `count` type; the cross, when the row can go, a small plain icon Button at its end. The current row as a sidebar's: `chip`, the `accent` bar, the strong weight.",
     "Drag a row: it stays in place at `opacity-cut` and the drop line (`ap-drop-line`, 2px `accent`) shows between the rows where it would go. Drop puts it there.",
     "From the keyboard: Ctrl+Shift+Up and Down move the focused row one place and the focus goes with it, as on the pins (board 34). `moveHint` says so under the list and is each row's description.",
     "One component for every ordered list: the pins, Choose tags' chosen tags, Settings › Tags' tags shown first and the kinds, the sidebar's sections and the rows inside them, in the sidebar and in Settings › Sidebar, and the viewer panel's parts (boards 34, 89, 59, 103, 123, 102). In the sidebar it draws a section's rows as SidebarRows look: the same height, icon, count and current bar. A list with ticks beside it (Choose tags) puts the ReorderList of the chosen above the checkboxes of the rest; a list whose rows can be hidden (the sidebar's sections, the panel's parts) puts the hidden ones under it the same way.",
     "A row's own control (`end`) is a small plain MenuButton or Button after the press, never inside it: the press stays one stop for Tab, the control the next.",
     "The words are the screen's."])

add("Card", "Content", 230, [
    ("title", "string | ReactNode", "A level 3 Heading, flush, at the top: what the card is about."),
    ("level", "2 | 3", "The title's Heading level. 3 (default) for a card among others in a section; 2 for a card that is itself a part of a page, with its own lead and state, such as a purpose on Models (board 99): the title in the panel type, `space-4` padding."),
    ("lead", "ReactNode", "Level 2: one or two lines under the title, in `mute`: what the part gives, what waits without it."),
    ("note", "string", "Short text at the right of the title, in `mute`."),
    ("end", "ReactNode", "One control at the right of the title, such as a MenuButton."),
    ("actions", "ReactNode", "Buttons at the foot, `space-2` apart: what can be done with this one thing."),
    ("aria-label", "string", "Names the card when it has no title."),
    ("children", "ReactNode", "What the card holds: a picture and its facts, a few settings, a check's result."),
], """row(h('div',{style:{width:300}},h(A.Card,{title:'Copy 1 of 3',note:'Suggested to keep',actions:[h(A.Button,{key:1,size:'sm'},'Keep only this'),h(A.Button,{key:2,size:'sm',variant:'plain'},'Show in folder')]},h(A.GridTile,{tone:'var(--thumb-cool)',ratio:'4 / 3'}),h(A.PropertyList,{items:[{label:'Size',value:'2.4 MB'},{label:'Folder',value:'D:\\\\refs\\\\poses'}]}))),h('div',{style:{width:300}},h(A.Card,{title:'Graphics card'},h('span',null,'NVIDIA GeForce RTX 4070, 12 GB'),h(A.Switch,{defaultChecked:true,label:'Use it for background work'}))),h('div',{style:{width:440}},h(A.Card,{level:2,title:'Tagging',lead:'Suggests tags for each picture, for you to accept or reject in Review.',end:h(A.Status,{tone:'ok',detail:'PixAI tagger is active'},'On')},h(A.DownloadRow,{ground:'panel',name:'PixAI tagger v0.9',mark:'Recommended',detail:'1.27 GB',state:'done',status:'Active'}))))""",
    "A raised box inside a panel that holds one thing: a copy among duplicates, a part of the settings, a check in About.",
    ["`raised` fill, `radius-md`, `space-3` padding, `space-2` between what it holds. No border, no shadow: it does not float.",
     "A title is a level 3 Heading, flush, at the top. A card that is a part of a page (a purpose on Models, board 99) takes `level` 2: the title as a level 2 Heading with its `lead` under it and its state (a Status) as `end`, `space-4` padding, `space-3` between what it holds. Rows that are raised themselves (a DownloadRow) take the `panel` ground inside it.",
     "Actions at the foot, quiet or plain, at most one primary in the view.",
     "Cards side by side are laid out by the screen (a grid of `column-*` tracks); a card never sets its own width.",
     "Replaces `dupes__card`, `bg-card` and `about__card` (board 100)."])

add("Facts", "Content", 150, [
    ("items", "{label, value, note?, mono?, tone?}[]", "The facts, in order: a label in the `label` style over the value; `note` a line under it in `mute`; `mono` for a number; `tone` (`ok`, `warn`, `danger`) for a value that is a result in words."),
    ("columns", "number", "At most this many columns, such as the Queue's four: as many when they fit, fewer where a column would be narrower than `column-xs`, so a narrow window needs no rule of its own. Default: as many as fit at `column-xs` (160px) each."),
    ("rows", "boolean", "One fact to a row for facts that are sentences (the site's Privacy: what goes online, when, and what it sends): the label at the left in the text colour, the value and the note in the two thirds at the right, lines between the rows, no boxes. Under 640px the label stands over them. `columns` does not apply."),
], """col(h('div',{style:{width:680}},h(A.Facts,{columns:4,items:[{label:'Waiting',value:'12,480',mono:true},{label:'Done today',value:'3,212',mono:true},{label:'Could not be processed',value:'6',mono:true,tone:'danger'},{label:'Image engine',value:'Ready',tone:'ok',note:'CUDA, 12 GB'}]})),h('div',{style:{width:520}},h(A.Facts,{items:[{label:'Files',value:'14',mono:true},{label:'Looks alike at',value:'0.91 and more'},{label:'Named after',value:'dusk_knight_04.jpg'}]})),h('div',{style:{width:680}},h(A.Facts,{rows:true,items:[{label:'Checking for updates',value:'When you press Check for updates, or once a day if you turned that on.',note:'Asks GitHub for the newest release. Says only that it comes from smidja-explorer.'},{label:'Downloading a model',value:'Only when you press Download and agree to its licence.',note:'Fetches the model files. Nothing about your library is sent.'}]})))""",
    "Facts side by side, each in a raised box: a label over its value.",
    ["Each fact: `raised` fill, `radius-md`, `space-2` by `space-3` padding, the label over the value `space-half` apart, an optional note under it in `mute`.",
     "Laid out as a grid with `space-2` between the boxes: at most `columns` columns, none narrower than `column-xs`, or as many as fit at `column-xs`.",
     "It is a description list (`dl`): each label a `dt`, its value a `dd`.",
     "Replaces `queue__fact` and `lookalikes__fact`, which drew the same box twice, once with a flush heading and once without (board 100).",
     "`rows` is for facts that are sentences, never for figures: a box of three narrow columns of prose reads badly. Each fact is a row, `space-3` above and below, a `line` between rows; the label in the text colour at the left third, the value and its note at the right. In an article it is the guide's and the site's `facts` block whose lines have a note (board 145, Privacy)."])

add("Snippet", "Content", 260, [
    ("children", "string", "The text, exactly as it is copied: a path, a command, a client's settings."),
    ("label", "string", "Above the well in `label` type: `Claude Desktop`, `Claude Code`."),
    ("aria-label", "string", "Names the text when it has no label."),
    ("copyLabel", "string", "Default `Copy`."),
    ("copiedLabel", "string", "Shown for two seconds after a copy, with the check icon. Default `Copied`."),
    ("copied", "boolean", "The copied state, for a still board; leave out to let it keep its own."),
    ("onCopy", "() => void", "The screen copies the text (Go writes the clipboard) and the button says Copied."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:12,maxWidth:560}},h(A.Snippet,{label:'Claude Code'},'claude mcp add smidja-explorer -- "C:\\\\Users\\\\you\\\\AppData\\\\Local\\\\Programs\\\\smidja explorer\\\\smidja.exe" mcp'),h(A.Snippet,{label:'Claude Desktop',copied:true},'{\\n  "mcpServers": {\\n    "smidja-explorer": {\\n      "command": "C:\\\\\\\\Users\\\\\\\\you\\\\\\\\AppData\\\\\\\\Local\\\\\\\\Programs\\\\\\\\smidja explorer\\\\\\\\smidja.exe",\\n      "args": ["mcp"]\\n    }\\n  }\\n}'))""",
    "Text to copy as it is: a path, a command, the settings another program needs. Mono on `raised`, with one Copy button.",
    ["For text the owner pastes somewhere else, whole: an MCP client's settings, a command, a path to give another program. Text only to read is a PropertyList with `mono`.",
     "The well is `raised` with `radius-md`; the text is `count` type (mono 12/18), wrapped anywhere, scrolling in itself past 240px. It is focusable, so it can be selected with the keyboard; the ring is inside its edge.",
     "One quiet `xs` button at the top right, `Copy`; after a press it says `Copied` with the check icon for two seconds, then `Copy` again. A copy that failed is a Toast, not the button.",
     "The text is the screen's and is copied exactly as shown; the snippet never shortens it. Several snippets for several programs stand one under the other, each with its label.",
     "Never for anything secret: a key or a password is never shown to be copied."])

# The guide and the site (boards 138 to 145)
add("Article", "Content", 560, [
    ("title", "string", "The article's title, in the `display` style (28/34)."),
    ("kicker", "string", "Over the title in `label` type: where the article sits, such as the guide's section (`Sequences`)."),
    ("lead", "string", "One or two sentences under the title, in `reading` type in `mute`: what the article lets you do."),
    ("meta", "string", "A line of facts under the lead in `count` size: the version it was written for, how long it takes."),
    ("children", "ReactNode", "The body, as plain markup: `h2`, `h3`, `p`, `ul`, `ol`, `a`, `code`, key Badges, and Callout, Figure, Snippet and KeyHints between the paragraphs."),
    ("end", "ReactNode", "Under the body, over a hairline: the PageNav, a Was this page useful line, the date."),
    ("aria-label", "string", "Names the article when its title does not say enough."),
], """h('div',{style:{maxWidth:680}},h(A.Article,{kicker:'Sequences',title:'Finding sequences',lead:'The app finds pictures that are the steps of one drawing. You confirm the ones that are, and step through them in the viewer.',meta:'For version 0.9 · 4 minutes'},h('h2',null,'Answer a suggestion'),h('p',null,'Open ',h('strong',null,'This might be a sequence'),' under To sort out in the sidebar. Press ',h(A.Badge,{variant:'key'},'A'),' to confirm or ',h(A.Badge,{variant:'key'},'R'),' if it is not one.'),h(A.Callout,{tone:'tip',label:'Tip'},'Up and Down step through a sequence in the viewer; Left and Right still go through the folder.'),h('ol',null,h('li',null,'Choose a sequence in the list.'),h('li',null,'Check its steps on the right.'),h('li',null,'Confirm it, or say it is not one.'))))""",
    "A long text to read: an article of the guide, in the app and on the web, and the site's pages of words.",
    ["Its head is the kicker (where it sits, `label` type), the title (`display`, 28/34), the lead (`reading`, 15/24, `mute`) and a line of facts; `space-2` between them, `space-6` to the body.",
     "The body is `reading` type (15/24) at the `measure-text` width (680px), never wider, whatever the room: a long line is hard to follow. The screen places the article; the article sets its own width.",
     "Inside the body the screen writes plain markup and the article types it: `h2` (`heading`, 20/28, 32px above), `h3` (`title`, 24px above), paragraphs and lists `space-3` apart, links underlined in `text` (never a colour), `code` in mono on `raised`. A key is a key Badge, inline; several keys are KeyHints.",
     "Between paragraphs: Callout, Figure, Snippet and KeyHints, `space-4` above and below. Never a Card or a Banner in an article: a Callout is the box beside the text.",
     "Steps are an ordered list, one action each, in the order they are done. Names on screen are written as the screen writes them, in bold.",
     "In the app and on the web it is the same article: the guide's text is one source, drawn by this component in both (boards 139 and 144)."])

add("Callout", "Content", 230, [
    ("tone", "'note' | 'tip' | 'caution'", "`note` (the info icon): something worth knowing. `tip` (sparkle): a quicker way. `caution` (alert, the icon and the word in `warn`): something that cannot be undone or costs a lot. Default `note`."),
    ("label", "string", "The kind in a word, first, in 600: `Note`, `Tip`, `Caution` (the screen's text, so it translates)."),
    ("title", "string", "A few words after the label, in 600, when the box says one thing with a name."),
    ("children", "ReactNode", "One to three sentences."),
], """col(h('div',{style:{maxWidth:560}},h(A.Callout,{tone:'note',label:'Note'},'Sequences are found only in library folders, and only among pictures in one folder.')),h('div',{style:{maxWidth:560}},h(A.Callout,{tone:'tip',label:'Tip'},'Press Enter on a sequence to see it as a film, one step at a time.')),h('div',{style:{maxWidth:560}},h(A.Callout,{tone:'caution',label:'Caution',title:'Not a sequence is remembered'},'The pictures are never suggested together again. Undo takes the answer back.')))""",
    "A box beside the text of an article: a note, a tip or a caution.",
    ["`raised` fill, `radius-md`, `space-3` padding, the icon then the words `space-2` after it, `body` type (13/20) so it reads as an aside to the article's 15/24.",
     "The kind is said in a word (`label`) as well as by the icon: never colour or icon alone. Only `caution` takes a colour: its icon and word in `warn`.",
     "At most one in a short article and never two in a row; a callout that grows past three sentences is a section of its own.",
     "Only in an Article. A screen's message is a Banner, an InlineError or a Toast, never a Callout."])

add("Figure", "Content", 360, [
    ("children", "ReactNode", "The screen shown: the board's own components laid out as the screen, shown at `zoom`."),
    ("src", "string", "In place of children, in the built guide: an image of the app. It fills the frame's width at its own proportions."),
    ("width", "number", "The image's size in pixels, with `height`, so its place is kept before it loads."),
    ("height", "number", ""),
    ("zoom", "number", "How small the screen inside is drawn, such as `0.5` for a 1440px screen in a 720px frame."),
    ("ratio", "string", "The frame's aspect ratio, `16 / 10` for a window; what does not fit is cut at the frame."),
    ("tone", "string", "The placeholder's fill while there is no screen (`var(--thumb-cool)`)."),
    ("marks", "{n?, x, y}[]", "Numbered marks over the screen, `x` and `y` in percent of the frame; numbered 1, 2, 3 in order unless `n` is given. The caption or the text says what each number is."),
    ("frame", "'window' | 'plain'", "`window` (default): a 1px `line` edge on the `bg` ground, as the app's window. `plain`: no edge, for a picture that is not a screen."),
    ("caption", "string", "Under the frame in `mute`: what to look at."),
    ("alt", "string", "What the picture shows, for a screen reader."),
], """h('div',{style:{width:520}},h(A.Figure,{ratio:'16 / 10',caption:'1 The suggestions, the surest first. 2 The steps of the one chosen. 3 The answers.',alt:'The Sequences tab',marks:[{x:22,y:40},{x:66,y:38},{x:80,y:88}]},h('div',{style:{width:1040,height:650,background:'var(--bg)',padding:8,boxSizing:'border-box',display:'flex',gap:8}},h('div',{style:{flex:'0 0 320px',background:'var(--panel)',borderRadius:10}}),h('div',{style:{flex:1,background:'var(--panel)',borderRadius:10}}))))""",
    "A picture of the app in an article or on the site: the screen in a frame, numbered marks over it and a caption under it.",
    ["The frame is `radius-md` with a 1px `line` edge on the `bg` ground, so a white panel of the screen still reads against a white page.",
     "Marks are `accent` discs with the number in mono `on-accent`, ringed with `panel` so they stand on any screen. At most five; the caption or the text after it says each number in order.",
     "A screenshot shows the scratch library, never the owner's files, in the language of the article (docs/guide/style.md). On a board the screen is the design system's own components, shown at `zoom`.",
     "The caption says what to look at, not what the picture is: `The steps of the sequence chosen`, not `Screenshot of the Sequences tab`."])

add("PageNav", "Navigation", 110, [
    ("prev", "{label, title}", "The article before: its word (`Previous`) over its title. Leave out on the first."),
    ("next", "{label, title}", "The article after, at the right. Leave out on the last."),
    ("onPrev", "() => void", ""),
    ("onNext", "() => void", ""),
    ("aria-label", "string", "Names the navigation: `Other articles`."),
], """h('div',{style:{maxWidth:680}},h(A.PageNav,{'aria-label':'Other articles',prev:{label:'Previous',title:'Look-alike groups'},next:{label:'Next',title:'Descriptions and models'}}))""",
    "The foot of an article: the one before and the one after.",
    ["Two raised boxes side by side, each half the width: the chevron, then the word in `label` size `mute` over the title in 600. Hover is `chip`.",
     "The order is the guide's contents; the first has no Previous, the last no Next, and the other keeps its half.",
     "Keys: in the guide tab Alt+Left and Alt+Right go back and forward through what you read; the PageNav is a press, not a key (board 139)."])

add("Wordmark", "Content", 140, [
    ("name", "string", "The product's name; default `smidja explorer`, as the window, the tray and the installer say."),
    ("mark", "ReactNode", "Leave out: the app's mark is drawn, the loupe over pixel tiles (`design/icons/07-loupe-pixel.svg`). Give one only for a picture of the mark at another size."),
    ("ground", "'light' | 'dark'", "`light` (default) for a light or unknown ground: the paper tiles keep their stone edge. `dark` only where the ground is known to be dark: the mark as picked (`07-loupe-pixel-on-dark.svg`)."),
    ("size", "'xs' | 'sm' | 'lg'", "`sm` (default): `title` type, the mark 32px, in the site's bar and foot and the guide's head. `lg`: `display` type, the mark 48px, the home page and About. `xs`: `body` type, the mark 16px, in the window's TitleBar only (board 180)."),
    ("title", "string", "Tooltip."),
], """col(row(h(A.Wordmark,{}),h('span',{style:{display:'inline-flex',padding:'8px 12px',borderRadius:8,background:'#202020',color:'#ffffff'}},h(A.Wordmark,{ground:'dark'}))),h(A.Wordmark,{size:'lg'}),h(A.Wordmark,{size:'xs'}))""",
    "The app's name and mark, wherever the product names itself: the site's bar and foot, the guide's head, About.",
    ["The mark is the app icon, the loupe over pixel tiles (07, chosen 2026-12-08; `design/icons/README.md`), in its own four colours: the one place the chrome shows a colour that is not an image's.",
     "It is pixel art on a 16 px grid, so it is shown only at a whole multiple of it, never smoothed: 32px beside the `title`-sized name (2x), 48px at `lg` (3x), and 16px (1x) at `xs`, beside `body`-sized type in the window's TitleBar, the size Windows gives a window's icon in its title bar. 24px, the size the name's line would suggest, is 1.5x and blurs every edge; 16px is too small beside 15px type, so `xs` is only the title bar's. The box is the mark's size; the name's line is centred on it.",
     "`ground`: `light` (the version with the stone edge on the paper tiles) wherever the ground is light or unknown; `dark` only on a known dark ground, such as the dark taskbar.",
     "The name is in `text`, 600: smidja explorer, chosen 2026-12-08 (ADR 0064), written in lower case in every language, Czech too; every place it lands is this component, from the site's one setting."])

add("SiteHeader", "Navigation", 170, [
    ("wordmark", "ReactNode", "A Wordmark, at the left; it links to the home page."),
    ("links", "{label, href?, current?}[]", "The site's pages: Features, Guide, Download, Privacy. The page you are on is `current`: a `chip` fill and 600, and `aria-current`."),
    ("navLabel", "string", "Names the pages' list."),
    ("languageLabel", "string", "The other language in its own words (`Čeština` on an English page, `English` on a Czech one); a link to the same page in it."),
    ("languageHref", "string", ""),
    ("languageLang", "string", "The other language's code, for the link's `lang`."),
    ("downloadLabel", "string", "The one primary button, `Download`, at the right; left out on the download page itself."),
    ("onDownload", "() => void", ""),
    ("narrow", "boolean", "Below the `narrow` breakpoint: the pages fold into a menu button at the right, opened under the bar; Download moves into the page."),
    ("open", "boolean", "The narrow menu open, for a still board; leave out to let it keep its own."),
    ("onToggle", "(open: boolean) => void", ""),
    ("menuLabel", "string", "Names the menu button: `Pages`."),
], """col(h('div',{style:{width:900,background:'var(--bg)'}},h(A.SiteHeader,{wordmark:h(A.Wordmark,{}),navLabel:'Pages',links:[{label:'Features'},{label:'Guide',current:true},{label:'Download'},{label:'Privacy'}],languageLabel:'Čeština',languageLang:'cs',downloadLabel:'Download'})),h('div',{style:{width:360,background:'var(--bg)'}},h(A.SiteHeader,{narrow:true,open:true,menuLabel:'Pages',wordmark:h(A.Wordmark,{}),navLabel:'Pages',links:[{label:'Features'},{label:'Guide',current:true},{label:'Download'},{label:'Privacy'}],languageLabel:'Čeština',languageLang:'cs'})))""",
    "The site's top bar: the wordmark, the pages, the other language, Download.",
    ["A `panel` bar on the `bg` page, its content at most `site-max` (1200px) wide, centred; `space-3` by `space-6` padding.",
     "The pages are plain links 32px tall; the current one `chip` and 600, as the app marks the current item. One primary button, Download.",
     "The other language is one link in its own words, to the same page in that language; never a flag.",
     "Narrow (under 640px): the wordmark, the language and a menu button; the pages open under the bar as a column. Download is the page's own DownloadButton there."])

add("SiteFooter", "Navigation", 220, [
    ("wordmark", "ReactNode", "A Wordmark, over a line about the app."),
    ("about", "string", "One sentence under the wordmark."),
    ("columns", "{title, links: string[]}[]", "Columns of links under their labels: Product, Guide, Project."),
    ("note", "ReactNode", "The last line over a hairline: the licence, the source, the language."),
], """h('div',{style:{width:900,background:'var(--bg)'}},h(A.SiteFooter,{wordmark:h(A.Wordmark,{}),about:'A reference library for artists, on your own computer.',columns:[{title:'Product',links:['Features','Download','Release notes','System requirements']},{title:'Guide',links:['First start','Searching','Tags and review','Keyboard']},{title:'Project',links:['Privacy','Licences','Source code']}],note:'Free software under the MIT licence. Nothing you keep in the app leaves your computer.'}))""",
    "The site's foot: the wordmark, columns of links and one last line.",
    ["On the `bg` ground, no panel: the page ends quietly. Columns at least `column-xs` wide, as many as fit, so a narrow page needs no rule of its own.",
     "Labels in `label` type; links in `text`, underlined on hover only.",
     "The last line over a 1px `line` hairline in `mute`: the licence and what the app keeps to itself."])

add("FeatureBlock", "Content", 380, [
    ("title", "string", "What the feature lets you do, in the `display` style (28/34); `hero` 40/48."),
    ("kicker", "string", "Over the title in `label` type: the feature's name when the title is a sentence."),
    ("children", "ReactNode", "One or two sentences in `reading` type, `mute`."),
    ("points", "string[]", "Up to four short points, each with the check icon."),
    ("figure", "ReactNode", "A Figure of the app doing it."),
    ("side", "'start' | 'end'", "Where the figure sits; the site alternates them down a page. Default `end`."),
    ("level", "'section' | 'hero'", "`hero`: the first block of the home page, the title `h1` in `hero` type and `actions` under the points."),
    ("actions", "ReactNode", "Hero only: the DownloadButton and one plain link."),
    ("stacked", "boolean", "The figure under the words whatever the width: a narrow board, or a block in one column."),
    ("lit", "number", "Retired with ScrollStory, which alone sets it (board 203): the point the reader is at, that point in `text`, the others in `mute`. Leave out: every point in `text`."),
], """h('div',{style:{width:900}},h(A.FeatureBlock,{kicker:'Sequences',title:'See how a drawing was made',points:['Found from names, post pages and likeness','Only the ones the app is almost sure of','Step through them in the viewer'],figure:h(A.Figure,{ratio:'4 / 3',tone:'var(--thumb-warm)',alt:'A sequence of four steps'})},'The app finds the sketch, lines, colour and final of one drawing among your pictures.'))""",
    "One feature on the site: a few words and their points beside a Figure.",
    ["Two columns, at least `column-md` each, 32px apart, centred on each other; where both do not fit the figure goes under the words, so a narrow page needs no rule of its own.",
     "The words: the kicker, the title (`display`), one or two sentences (`reading`, `mute`), up to four points with the check icon. At most `measure-text` wide.",
     "Down a page the figure changes side from block to block; `side` says which. The hero (`level` hero) is the home page's first block only, with the DownloadButton.",
     "A feature claims only what the app does today; something planned is not on the site."])

add("DownloadButton", "Actions", 110, [
    ("label", "string", "What you get: `Download for Windows`."),
    ("detail", "string", "Under it, smaller: the version, the kind of file and its size (`Version 0.9 · installer · 41 MB`)."),
    ("href", "string", "The file's address."),
    ("size", "'lg' | 'md'", "`lg` (default): the hero and the download page. `md`: in a release's notes."),
    ("onClick", "() => void", ""),
], """row(h(A.DownloadButton,{label:'Download for Windows',detail:'Version 0.9 · installer · 41 MB'}),h(A.DownloadButton,{size:'md',label:'Download',detail:'Portable zip · 40 MB'}))""",
    "The one way to download the app: what it is over its version and size.",
    ["The `accent` fill and `on-accent` words, `radius-md`, the download icon at 20px: the site's one primary action, as a primary Button is a view's.",
     "Two lines: the label in 600, the detail under it in `count` size. The detail always says the version and the size, so nobody downloads blind.",
     "One per page at `lg`; the portable zip and older versions are `md` or plain links beside it."])

add("FaceBox", "Content", 450, [
    ("x", "number", "The box's left edge as a fraction of the picture's width, 0 to 1."),
    ("y", "number", "Its top edge as a fraction of the picture's height, 0 to 1."),
    ("width", "number", "Its width as a fraction of the picture's width."),
    ("height", "number", "Its height as a fraction of the picture's height."),
    ("look", "'yours' | 'suggested' | 'none' | 'unread'", "`yours`: a person's, the owner said who it is or the picture's tag takes it as its example (board 147), a full 2px line and the name. `suggested`: a dashed 2px line, the name and its score. `none`: no one named, a thin 1px line and no words. `unread`: too small or unclear to be read, thin and dotted, never pressed. Default `none`."),
    ("label", "string", "The name (`Mira Hoshi`), for a suggestion with its score (`Kei Arima? 84%`), on a small plate under the lower left corner, on one line. Shown for `yours` and `suggested` only."),
    ("active", "boolean", "The strong state: the face whose row is under the pointer, or the box under it."),
    ("onClick", "() => void", "Makes it a button: opens the face's menu. Not for `unread`."),
    ("move", "{value, valueText, describedBy?, onPointerDown, onPointerMove, onPointerUp, onWheel, onKeyDown}", "Makes it a box the owner drags and sizes, in place of `onClick`: the square of a tag's picture (board 231). It takes the focus and is a slider to a screen reader, its place and size read out as `valueText`; the screen moves it."),
    ("aria-label", "string", "Names it: `Mira Hoshi`, `A face, no one named`. Default the label."),
], """(function(){function pic(bg,active){return h('div',{style:{position:'relative',width:300,height:200,borderRadius:8,background:bg}},h(A.FaceBox,{x:0.08,y:0.14,width:0.2,height:0.4,look:'yours',label:'Mira Hoshi',onClick:function(){}}),h(A.FaceBox,{x:0.36,y:0.2,width:0.18,height:0.36,look:'suggested',label:'Kei Arima? 84%',active:active,onClick:function(){}}),h(A.FaceBox,{x:0.62,y:0.24,width:0.14,height:0.28,look:'none','aria-label':'A face, no one named',onClick:function(){}}),h(A.FaceBox,{x:0.84,y:0.3,width:0.08,height:0.16,look:'unread','aria-label':'A face too small to be read'}));}return row(pic('linear-gradient(160deg, var(--thumb-warm), var(--thumb-cool))',false),pic('#f4f1ea',true),pic('#101010',false),h('div',{style:{position:'relative',width:300,height:200,borderRadius:8,overflow:'hidden',background:'linear-gradient(160deg, var(--thumb-warm), var(--thumb-cool))'}},h('div',{style:{position:'absolute',left:90,top:40,width:120,height:120,borderRadius:4,boxShadow:'0 0 0 100vmax rgba(21, 21, 21, 0.45)'}}),h(A.FaceBox,{x:0.3,y:0.2,width:0.4,height:0.6,active:true,'aria-label':'The square',move:{value:50,valueText:'30% from the left, 20% from the top, 60% of the picture'}})));})()""",
    "A mark on a picture: a box round a face, with the person's name when there is one. The one way anything is marked on a picture.",
    ["Placed by fractions of the picture (`x`, `y`, `width`, `height`, 0 to 1), absolutely, inside a positioned element that has the picture's box. That element takes the viewer's transform, so the boxes turn, flip and zoom with the picture; the box knows nothing of zoom or turn.",
     "It reads on any picture, light or dark: the line in `panel` with a `stroke` hairline in `text` outside it, the two colours a tile's badge and a Checkbox on a picture use. Never a state colour.",
     "Four looks. Yours: a person's, the owner said who it is or the picture's tag takes it as its example, a full `stroke-strong` line and the name. Suggested: the same line dashed, as everything a model proposed is dashed, with the name and its score. No one's: a thin `stroke` line, no words. Unread: a face too small or unclear to be read, thin and dotted, and never a button.",
     "The label sits under the lower left corner on a small plate, on one line: `panel` with `text` for yours, `accent` at 80% with `on-accent` for a suggestion. The screen writes it, the score formatted by the format module.",
     "`active` is the strong state, for the face whose row is under the pointer (RelationList `onActive`): the full strong line with a hairline on both sides. A pressable box takes it under the pointer too.",
     "With `onClick` it is a button, named by `aria-label` or its label, and opens the face's menu; keyboard focus is the `ring`. Without, it is a picture's mark (`role=\"img\"`).",
     "The boxes are drawn on request (board 147): the screen decides when; in look-only mode none is drawn.",
     "With `move` it is a box the owner places, the square of a tag's picture (board 231), in the `active` state: it takes the focus and the ring, the pointer drags it, the wheel over it and Ctrl+ and Ctrl− size it, the arrows move it; to a screen reader it is a slider whose value is its place and size in words. It has no handles. The screen does the arithmetic and draws the shade outside it."])

add("FaceCutout", "Content", 150, [
    ("src", "string", "The picture the face is cut from: the file's own thumbnail. Without one the frame is empty."),
    ("place", "{width, height, left, top}", "Where the picture goes in the frame, in px, so that the face fills it: the picture's size and its offset from the frame's top left. The screen works it out from the face's box. Without one the picture covers the frame."),
    ("turn", "0 | 1 | 2 | 3", "Quarter turns clockwise the picture is drawn with; `place` is where it goes once turned. Default 0."),
    ("icon", "IconName", "Without a picture: the icon in its middle at 16px, a tag's kind (board 230). Round it has no ground, so pictures and icons of a list keep one edge; square it stands on the raised ground."),
    ("size", "number", "The frame's side in px: 20 in a row of a list, 40 in a row of faces, 56 among a tag's faces, 72 beside Why and where a tag is shown alone, 96 in the grid of the Faces view. Default 40."),
    ("shape", "'square' | 'round'", "`round` where the face stands for a person in place of an icon: a tag's row. Default `square`."),
    ("waiting", "boolean", "Dashed and empty: a picture that gave no face yet and waits for the owner's answer."),
    ("tone", "string", "A flat colour in place of a picture, for a mockup."),
    ("selected", "boolean", "Ticked in a grid of faces (the Faces view, board 151): the 3px `accent` edge of a selected GridTile, and `aria-pressed` on the button. Leave out where faces are not selected."),
    ("focused", "boolean", "For a still board: drawn with the `ring`, the face the keys are on."),
    ("suggested", "boolean", "Only suggested, not yet the owner's: a face the match suggests for a person (board 163). A 1px dashed `mute` edge inside the frame, as GridTile's `suggested`; a face the owner confirmed is drawn without it."),
    ("badge", "string", "In a grid of faces: a short word at the bottom left on a `panel` fill in mono, as GridTile's badge: the match's score of a suggested face (`91%`). The screen formats it."),
    ("children", "ReactNode", "In a grid of faces: one control at the top left over the face, as GridTile's overlay: Review's tick, a Checkbox with `onPicture` (board 163). Its presses stay in it. With `children` or `badge` the cut-out stands in a positioned box of its size, so the tick is never inside the cut-out's button."),
    ("onClick", "(event) => void", "Makes it a button: opens the face's picture, or its menu; in a grid of faces the screen reads Ctrl and Shift from the event to tick a run, as Review's tiles."),
    ("aria-label", "string", "Names it: `The matched face`, `A face used, 3 of 9`. Without a name it is decoration beside words that say who it is."),
], """(function(){var T='data:image/svg+xml,'+encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" width="72" height="96"><rect width="72" height="96" fill="#8c7767"/><rect width="72" height="40" fill="#6b7f93"/><circle cx="50" cy="24" r="9" fill="#f2f2f2"/></svg>');return row(h(A.FaceCutout,{size:72,tone:'var(--thumb-warm)','aria-label':'The matched face'}),h(A.FaceCutout,{size:56,tone:'var(--thumb-cool)','aria-label':'A face used, 1 of 9',onClick:function(){}}),h(A.FaceCutout,{size:56,waiting:true,'aria-label':'A picture with several faces, not clear which'}),h(A.FaceCutout,{tone:'var(--thumb-warm)'}),h(A.FaceCutout,{size:20,shape:'round',tone:'var(--thumb-cool)'}),h(A.FaceCutout,{size:20,shape:'round',tone:'var(--thumb-warm)'}),h(A.FaceCutout,{size:20,shape:'round',icon:'tag'}),h(A.FaceCutout,{size:72,icon:'tag','aria-label':'No picture of still life yet'}),h(A.FaceCutout,{size:72,turn:1,src:T,place:{width:96,height:72,left:-12,top:0},'aria-label':'A picture turned once'}),h(A.FaceCutout,{size:96,tone:'var(--thumb-cool)','aria-label':'A face, 1 of 12',onClick:function(){}}),h(A.FaceCutout,{size:96,tone:'var(--thumb-warm)',selected:true,'aria-label':'A face, 2 of 12, selected',onClick:function(){}}),h(A.FaceCutout,{size:96,tone:'var(--thumb-cool)',focused:true,'aria-label':'A face, 3 of 12',onClick:function(){}}),h(A.FaceCutout,{size:96,tone:'var(--thumb-warm)',suggested:true,badge:'91%','aria-label':'A face suggested for Mira Hoshi, 91%',onClick:function(){}},h(A.Checkbox,{onPicture:true,defaultChecked:true,'aria-label':'Tick this face'})),h(A.FaceCutout,{size:96,tone:'var(--thumb-cool)','aria-label':'A face of Mira Hoshi',onClick:function(){}},h(A.Checkbox,{onPicture:true,'aria-label':'Tick this face'})));})()""",
    "A face cut out of a picture: the picture's own thumbnail behind a small frame, placed so that the face fills it. The one way a face is shown outside its picture.",
    ["No picture of a face is made or stored (ADR 0065): the frame hides the rest of the thumbnail. The screen gives the thumbnail's address and `place`, the picture's size and offset inside the frame; the component knows nothing of boxes.",
     "A square frame with 4px corners and a `line` edge on `chip`; `round` where it stands in place of a kind's icon for a person recognised by face (a tag's row in the sidebar and the tag manager, board 146).",
     "It also draws a tag's picture (board 230): the owner's covers the frame; a tag with neither a picture nor a face shows its kind's `icon` in the middle at 16px, without a ground when round, so pictures and icons of one list keep one edge. `turn` draws a picture in the owner's quarter turns.",
     "Five sizes in use: 20px in a row, 40px in a row of faces (RelationList draws it), 56px among the faces a tag is recognised by, 72px beside Why in Review and where a tag is shown alone (the tag manager's panel, About this tag), 96px in the grid of the Faces view (board 151).",
     "In a grid of faces a cut-out is selected as a tile is: `selected` draws GridTile's 3px `accent` edge and sets `aria-pressed`; the keys' place is the `ring`. The grid, its keys and the SelectionBar are the screen's; the cut-out only draws.",
     "`waiting` is the dashed frame of everything not settled yet: a picture with several faces where it is not clear which is the person.",
     "In the Faces view's grid (board 163) a face is a tile of Review: the tick at the top left (`children`, a Checkbox with `onPicture`), the score of a suggested face on the `badge`, a suggested face dashed (`suggested`), a confirmed one not; the cursor is the `ring` (`focused` on a board). The ticks are the screen's, as Review's; `selected` stays for a grid that selects, not one that ticks.",
     "With `onClick` it is a button, named by `aria-label`, with a `text` edge under the pointer and the `ring` on keyboard focus. Without a name it is hidden from a screen reader: the words beside it say who it is.",
     "A small face in a large picture is soft at 72px, being cut from the large thumbnail and not from the file."])

add("Strip", "Content", 150, [
    ("items", "T[]", "The tiles in their order. On a board, GridTile props each (`src`, `tone`, `height`, `label`, `suggested`; `name` or `alt` names the button); in the app any item, drawn by `renderTile`."),
    ("current", "number", "The index of the item shown: chosen (a selected GridTile) and kept in view. Leave out to let it keep its own (`defaultCurrent`)."),
    ("renderTile", "(item: T, current: boolean) => ReactNode", "The tile of an item, a GridTile at the strip's one height: selected when current, with a caption or dashed (`suggested`) as its screen says, such as a sequence's step and its role."),
    ("onShow", "(index: number) => void", "A click, or Left and Right from a tile: show this item."),
    ("centred", "boolean", "Centre the tiles when they take less than the width, as the viewer's strip does."),
    ("aria-label", "string", "What the strip shows: `Files in this folder`, `Steps of this sequence`."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:12,maxWidth:520}},h(A.Strip,{'aria-label':'Files in this folder',centred:true,current:2,items:[{tone:'var(--thumb-cool)',height:54,name:'pose-012.png'},{tone:'var(--thumb-warm)',height:54,name:'pose-013.png'},{tone:'var(--thumb-cool)',height:54,name:'pose-014.png'},{tone:'var(--thumb-warm)',height:54,name:'pose-015.png'},{tone:'var(--thumb-cool)',height:54,name:'pose-016.png'}]}),h(A.Strip,{'aria-label':'Steps of this sequence',current:1,items:[{tone:'var(--thumb-warm)',height:54,label:'Sketch',name:'knight-1.png'},{tone:'var(--thumb-cool)',height:54,label:'Lines',name:'knight-2.png'},{tone:'var(--thumb-warm)',height:54,label:'Flats',name:'knight-3.png',suggested:true}]}))""",
    "A row of tiles of one height that scrolls sideways: the viewer's strip of the folder's files, a sequence's strip and its film (board 167). The one shown is chosen and kept in view.",
    ["Each tile is a button around a GridTile `thumb-sm` (54px) wide, `space-2` apart; the one shown is a selected GridTile (the 3px `accent` edge) and `aria-current`, and it is scrolled into view whenever it changes, the strip scrolling and nothing around it.",
     "Left and Right from a tile show the one before or after and move the focus with it; their keys stay in the strip, so the viewer's own Left and Right do not run twice. A click shows the tile. Each button is named by the file's name.",
     "The tiles take a caption (a step's role) or a dashed edge (a step only offered) from the screen, through GridTile; the strip draws nothing of its own on them.",
     "`centred` centres a short strip, as the viewer's; a sequence's strip starts at the left.",
     "One pattern, one component: the viewer's strip, a sequence's strip and film are this, never a row drawn by hand."])

add("TitleBar", "Navigation", 260, [
    ("name", "string", "The product's name beside the mark; default `smidja explorer`, as Wordmark."),
    ("brand", "'name' | 'mark' | 'none'", "`mark`: the mark alone, the name its tooltip and accessible name; the window's use, with `tabs`. `name` (default): the mark and the name, a Wordmark `xs`, for the bar of its own. `none`: neither."),
    ("ground", "'light' | 'dark'", "As Wordmark: `dark` only on a known dark ground (Graphite)."),
    ("tabs", "ReactNode", "The tabs (a Tabs with `fit` shrink, and +) on the bar's own line after the mark: the window's one row. They shrink to `tab-min`, then scroll, before the empty part after them falls under `caption-drag`. Leave out only for a bar of its own (board 180's option A, dropped)."),
    ("children", "ReactNode", "The window's own items before its buttons: the pills of the work going on and the Tools menu, centred on the bar's line, at the right end of an area at least `caption-end` wide when the tabs share the line."),
    ("minimiseLabel", "string", "Names the minimise button. Default `Minimise`."),
    ("maximiseLabel", "string", "Names the maximise button. Default `Maximise`."),
    ("maximised", "boolean", "The window is maximised: the middle button is Restore, its face the `restore` icon (two boxes), named by `restoreLabel`. The screen passes the window's state and changes it on every maximise and restore, by the button, a double click on the caption or Windows' snap."),
    ("restoreLabel", "string", "Names the middle button while `maximised`. Default `Restore`."),
    ("closeLabel", "string", "Names the close button. Default `Close`."),
    ("onMinimise", "() => void", ""),
    ("onMaximise", "() => void", "Maximise, or restore a maximised window (with `maximised`)."),
    ("onClose", "() => void", ""),
    ("hovered", "'minimise' | 'maximise' | 'close'", "Draws a button under the pointer, for a still board: close turns `danger`."),
    ("aria-label", "string", "What the bar is: `Window`."),
], """col(h('div',{style:{width:760}},h(A.TitleBar,{'aria-label':'Window'},h(A.Button,{size:'sm',variant:'plain'},'Tools'))),h('div',{style:{width:760}},h(A.TitleBar,{brand:'mark',hovered:'close',maximised:true,'aria-label':'Window'},h(A.Status,{shape:'pill',tone:'ok'},'Thumbnails 1,240 of 3,900'),h(A.Button,{size:'sm',variant:'plain'},'Tools'))),h('div',{style:{width:1000}},h(A.TitleBar,{brand:'mark','aria-label':'Window',tabs:h(A.Tabs,{fit:'shrink',items:['Pictures','Refs','Queue'],value:'Refs'})},h(A.Status,{shape:'pill',tone:'ok'},'Thumbnails 1,240 of 3,900'),h(A.Button,{size:'sm',variant:'plain'},'Tools'))))""",
    "The window's top, drawn in place of the system's title bar (ADR 0022, board 180): in the window one row, the mark, the tabs, the empty part that drags the window, the window's own items, and minimise, maximise and close.",
    ["The window uses it as one row (board 180, decided 2026-12-08): `tabs` given and `brand` `mark`. The 16px mark (a Wordmark `xs`'s, 1x of its grid) at `space-3` from the left edge, no name beside it: its tooltip and accessible name are the product's name. Then the tabs and +, bottom-aligned on a `space-2` top margin, the empty part, the window's items, and the buttons risen into that margin: 42px of chrome on `bg`, with no line under it; the tab shown carries the edge.",
     "Two things hold with the tabs on the line. The empty part after + keeps at least `caption-drag` (120px): the tabs shrink to `tab-min`, then scroll, before they eat it. The window's items sit at the right end of an area at least `caption-end` (360px) wide, so a pill that comes or goes changes no tab's width; only items wider than the area widen it.",
     "The empty part after +, the empty part of the items' area and, with `brand` `name`, the name are the window's caption: a drag moves the window, a double click maximises or restores it, a right click opens the system's menu. They carry `--wails-non-client-region: caption`; the three buttons carry `minimize`, `maximize` and `close`, so Windows treats them as its own and shows the snap layouts on maximise. The mark alone is not marked, so the pointer reaches it and its tooltip shows. The mark is inherited, so it never goes on a box that holds something to click: the items' area has an empty part of its own (`ap-titlebar__fill`) that carries it.",
     "The buttons are `caption-w` by `caption-h` (46 by 36), flush top right, `text` on nothing; under the pointer `raised`, close `danger` with `on-accent`. Their names are the screen's words (Minimise, Maximise, Close; in Czech Minimalizovat, Maximalizovat, Zavřít). Maximised, the middle one is Restore (Obnovit), its face the `restore` icon, as Windows draws it.",
     "`children` are the window's, not a tab's: the pills of the work going on (Status `pill`) and the Tools MenuButton, `space-1` apart, before the buttons. What belongs to one tab (the toolbar, Settings, Help, the search) stays in the tab.",
     "Without `tabs` it is a bar of its own, `caption-h` (36px) tall, the mark and the name a Wordmark `xs`, the tabs on a row under it: board 180's option A, built and dropped on 2026-12-08 for the 28px of height it took. It stays for the boards that show it. In full screen the screen hides the top with the rest of the chrome (ADR 0042).",
     "One pattern, one component: the window's top is this, and a board draws the window's buttons through it, never by hand."])

add("Reveal", "Content", 200, [
    ("children", "ReactNode", "The part of the page that comes into view: a band's heading, a Card, a Facts item."),
    ("index", "number", "Its place in a row of parts revealed together: each waits `motion-stagger` more than the one before. Default 0."),
    ("as", "string", "The element it is drawn as. Default `div`; `li` in a list."),
    ("shown", "boolean", "For a still board: `false` draws it before it came into view, `true` after. Leave out on a page: it shows itself the first time it is in view."),
], """row(h(A.Reveal,{shown:false},h(A.Card,{level:2,title:'Before',lead:'Not yet in view: lowered by reveal-rise, clear.'})),h(A.Reveal,{index:1},h(A.Card,{level:2,title:'Live',lead:'Rises and fades in once, the first time it is in view.'})),h(A.Reveal,{shown:true},h(A.Card,{level:2,title:'After',lead:'In view: in its place, whole.'})))""",
    "A part of a site's page that comes into view once: it rises and fades in, once, and stays.",
    ["On the site only (boards 185, 186): the heading of a band, then its cards or facts, `motion-stagger` apart by `index`; never in the app, never on the guide's articles, which are read and not watched.",
     "It rises `reveal-rise` (16px) and fades in over `motion-reveal` (360 ms, a quick start and a soft end), the first time a part of it is in view, 12% up from the bottom edge. Scrolling back does not hide it again.",
     "It hides nothing until script has run: without script, or before it runs, the part is simply there; with reduced motion it is there at once, with no movement.",
     "The pictures move, the chrome does not: a Reveal wraps whole parts (a heading, a card, a figure), never a button, a field or a line of a text."])

add("TileWall", "Content", 300, [
    ("tiles", "{ src?: string; tone?: string; ratio?: number }[]", "The pictures, dealt to the rows in turn; `ratio` is width over height, default 0.75. The site gives 24 to 36 of the demo library's thumbnails."),
    ("rows", "number", "How many rows. Default 3."),
    ("height", "number", "Each tile's height in px. Default 120 (`thumb-md`)."),
    ("still", "boolean", "Holds it where it is: a still board, or a page that asks for less."),
], """h('div',{style:{width:720}},h(A.TileWall,{rows:3,height:72,tiles:['#8c7767','#6b7f93','#a59a87','#3f4a55','#c9b79c','#74866d','#5d4b44','#b8c2cc','#927a6a','#2f3a44','#d9cbb4','#7b8f9e'].concat(['#8c7767','#6b7f93','#a59a87','#3f4a55','#c9b79c','#74866d','#5d4b44','#b8c2cc','#927a6a','#2f3a44','#d9cbb4','#7b8f9e']).map(function(t,i){return {tone:t,ratio:[0.75,1,0.7,1.33][i%4]};})}))""",
    "A wall of the library's pictures drifting slowly sideways: the home page's ground behind the hero (board 185).",
    ["Rows of GridTiles of one height, `space-2` apart, each row drifting the other way to the one above, a whole turn of a row taking `motion-drift` (120 s): slow enough to read as alive, not as a ticker. The edges fade out.",
     "Decoration: hidden from a screen reader, never a link, never in the tab order. The page says in words what it shows.",
     "It ends by itself: 30 s after it is first seen it stays where it is, so a page left open comes to rest. Before that it stops under the pointer and with `still`; with reduced motion it never moves.",
     "Only pictures of the demo library, whose licences are in the site's credits; never an owner's pictures."])

add("Showcase", "Content", 460, [
    ("items", "{ label: string; icon?: IconName; figure: ReactNode }[]", "One per feature: the tab's name and the Figure of the app doing it."),
    ("value", "number", "The index shown. Leave out to let it keep its own (`defaultValue`)."),
    ("defaultValue", "number", "The first shown. Default 0."),
    ("onChange", "(index: number) => void", "Called when it moves on or a tab is chosen."),
    ("auto", "boolean", "Moves on by itself every `motion-turn`, once round and back to the first, then stays. Default `true`; never under reduced motion."),
    ("paused", "boolean", "Draws it waiting, as under the pointer: for a still board."),
    ("progress", "number", "For a still board: how far the current tab's line has filled, 0 to 1; it does not move."),
    ("aria-label", "string", "What the tabs choose between: `What it does`."),
], """h('div',{style:{width:640}},h(A.Showcase,{'aria-label':'What it does',items:[{label:'Browse',icon:'folder',figure:h(A.Figure,{ratio:'16 / 10',tone:'var(--thumb-cool)',alt:'Browse'})},{label:'Tags and review',icon:'tag',figure:h(A.Figure,{ratio:'16 / 10',tone:'var(--thumb-warm)',alt:'Review'})},{label:'Search',icon:'search',figure:h(A.Figure,{ratio:'16 / 10',tone:'#a59a87',alt:'Search'})},{label:'Sorting out',icon:'images',figure:h(A.Figure,{ratio:'16 / 10',tone:'#3f4a55',alt:'Duplicates'})}]}))""",
    "The app's screens in one frame, one per feature, named by tabs over it: the home page's hero figure (board 185).",
    ["Tabs over one frame; the current tab is the `chip` fill in 600, as a SegmentedControl's choice. Under the current tab a `stroke-strong` line fills over `motion-turn` (6 s); full, the next screen crossfades in (`motion-crossfade`, 400 ms) and the next tab's line starts. It goes round once: after the last screen it is back at the first and stays there.",
     "It waits while the pointer is over it or the focus is in it, the line holding where it is. A tab pressed, or Left, Right, Home or End among the tabs, shows that screen and it moves on no more: the visitor chose.",
     "Under reduced motion it never moves on and nothing fades: the tabs change the screen at once.",
     "The tabs are a tab list, the frame its tab panel; each screen is a Figure with its own words for a screen reader. Without script the site draws the first screen alone, with the tabs' names as a list of what follows on the page."])

add("FeatureTiles", "Content", 1070, [
    ("items", "{ kicker?: string; title: string; text?: ReactNode; points?: string[]; figure: ReactNode }[]", "The features in order, as FeatureBlock's words, and the Figure under them; two or four of them."),
    ("control", "ReactNode", "The PlayButton of what the tiles play. Leave out where nothing plays."),
    ("stacked", "boolean", "One column whatever the width: a narrow board."),
], """h('div',{style:{width:1000,padding:16,background:'var(--bg)'}},h(A.FeatureTiles,{control:h(A.PlayButton,{state:'over'}),items:[{kicker:'Browsing',title:'Browse like in File Explorer',text:'Folders, tabs and the sidebar work the way you would expect.',points:['Tabs, pinned folders and favourites','Copy, move and rename, with undo'],figure:h(A.Figure,{tone:'var(--thumb-cool)',alt:'Browse'})},{kicker:'Tags and review',title:'Suggested tags, your call',text:'Accept or reject each with a key.',points:['A model never touches your own tags'],figure:h(A.Figure,{tone:'var(--thumb-warm)',alt:'Review'})},{kicker:'Search',title:'Search by word or colour',points:['Colour, palette or size'],figure:h(A.Figure,{tone:'#a59a87',alt:'Search'})},{kicker:'Sorting out',title:'Duplicates and drawing steps',points:['Exact and near copies, with a suggested keeper'],figure:h(A.Figure,{tone:'#3f4a55',alt:'Duplicates'})}]}))""",
    "The features of the home page as tiles, each with its words over a picture of the app that may play a small scene (board 240).",
    ["A grid of twelve columns, `space-3` apart: a wide tile (7) and a narrow one (5), then a narrow and a wide one, so four read as one block. Under the medium breakpoint (900px), or `stacked`, one column.",
     "A tile is `panel` on the page's `bg`, `radius-lg`: FeatureBlock's words at the top, the Figure at the foot, its frame one height in every tile so a row's pictures line up. Everything can be read at once; nothing waits for the scroll or follows it.",
     "The figure may hold a scene: a few of the app's own parts (a Field, Chips, GridTiles, a Toast) over the screenshot, going through a few steps. The scenes are the page's content, not the system's. Only transform and opacity move, over `motion-lens`, `motion-reveal` and `motion-quick`. One tile plays at a time, once, while it is in view; the pointer or the keyboard's focus on it plays it again.",
     "`control` holds the PlayButton: it stays at the foot of the view while the tiles are in it, its icon alone under the narrow breakpoint (640px), and stands under the tiles once all have played.",
     "Under the pointer a light follows it in the tile's rim (`stroke-strong` of `accent`, faded in over `motion-reveal`): the only movement of the tile itself.",
     "With reduced motion and without script there is no scene, no light and no button: each tile shows its screenshot, cut to the part its words are about."])

add("PlayButton", "Actions", 110, [
    ("state", "'playing' | 'paused' | 'over' | 'idle'", "`playing`: Pause. `paused`: Play. `over`: Play again, once all of it has played. `idle`: nothing to say yet, the button gone and its place kept. Default `playing`."),
    ("pauseText", "string", "`Pause`."),
    ("playText", "string", "`Play`."),
    ("againText", "string", "`Play again`."),
    ("compact", "boolean", "Its icon alone while it plays or is held, its word kept for a screen reader: over a narrow page's words."),
    ("onClick", "() => void", "A press; what it means is the state's."),
], """row(h(A.PlayButton,{}),h(A.PlayButton,{state:'paused'}),h(A.PlayButton,{state:'over'}),h(A.PlayButton,{compact:true}))""",
    "The button of what plays by itself on the site: Pause, then Play or Play again (boards 187 and 240).",
    ["44px high, `panel` with a `stroke` of `line`, so it is found over a picture and pressed with a finger. One look wherever something plays: at the foot of FeatureTiles, at the end of TryDemo's samples.",
     "What moves by itself for more than 5 s has one, or ends under the pointer and by itself (TileWall, Showcase). Pause brings what is playing to its end at once, never leaves it half way.",
     "On the site only: the app plays nothing by itself."])

add("ScrollStory", "Content", 520, [
    ("steps", "{ kicker?: string; title: string; text?: ReactNode; points?: string[]; figure: ReactNode; spots?: ({x: number; y: number} | null)[]; backdrop?: string }[]", "The features in order, as FeatureBlock's props: their words, and the Figure shown while each is in the middle of the view. With `lens`: `spots`, one per point, where in the frame (percent) that point is seen, `null` for a point the screen does not show; `backdrop`, the screenshot's address for the glow behind the frame."),
    ("side", "'start' | 'end' | 'alternate'", "Where the frame stays. `alternate`: the frame two thirds wide, the words a third, changing sides with every step (the site). Default `end`."),
    ("current", "number", "For a still board: the step shown, the others' words in `mute`. Leave out on a page: the step in the middle of the view."),
    ("stepHeight", "string", "Each step's height, the scroll it takes. Default the frame's height and 48px; a board gives px."),
    ("stacked", "boolean", "A column of FeatureBlocks, each with its own figure, whatever the width: a narrow board."),
    ("lens", "boolean", "Version 3 (board 203): a counter over each step's words with a line that fills as the step is read; the points lit one by one, the frame moving in on each point's spot (`story-zoom`, `motion-lens`), the rest of the frame dimmed round it; the screenshot glowing behind the frame (`story-blur`, `opacity-glow`)."),
    ("point", "number", "For a still board with `lens`: the point lit in the current step, -1 for none (the whole screen)."),
    ("progress", "number", "For a still board with `lens`: how far the current step is read, 0 to 1 (the counter's line)."),
    ("aria-label", "string", "Names the list of steps."),
], """h('div',{style:{width:900}},h(A.ScrollStory,{current:1,lens:true,point:0,progress:0.4,stepHeight:'200px','aria-label':'Features',steps:[{kicker:'Browsing',title:'Browse like File Explorer',points:['Tabs and pinned folders'],figure:h(A.Figure,{ratio:'16 / 10',tone:'var(--thumb-cool)',alt:'Browse'})},{kicker:'Tags and review',title:'Tags suggested, you decide',points:['Accept with Y, reject with N','Never touches your own tags'],spots:[{x:30,y:45},null],figure:h(A.Figure,{ratio:'16 / 10',tone:'var(--thumb-warm)',alt:'Review'})},{kicker:'Search',title:'Find it by words or colour',points:['A sentence, a colour, a size'],figure:h(A.Figure,{ratio:'16 / 10',tone:'#a59a87',alt:'Search'})}]}))""",
    "Retired, kept for board 203 (Earlier versions): features told down the page, the words scrolling by beside one frame that stays.",
    ["Retired on 2026-12-12: the site's features are FeatureTiles (board 240), and no movement follows the scroll. Do not use it on a new screen; it and its tokens `story-step`, `story-zoom`, `story-blur` and `opacity-glow` stay only so board 203 can be drawn. `story-top` is still the site's: where its sticky columns stand under the header.",
     "Two columns, the words 5 parts and the frame 7, 48px apart. Each step is a FeatureBlock's words, as tall as the frame and 48px more (`story-step`, 70vh, until the frame is measured), centred, so the next words come as the frame is passed, with no empty view between. With `side` `alternate` (the site) the frame is two thirds wide and the words a third, the first step's words at the left and each next step's on the other side; each step is then also as tall as the tallest step's words (`--story-text`), so the frame changes sides while no words stand beside it and never slides over the words coming in; the frame glides across to face them over `motion-crossfade`; the step in the middle of the view is in `text`, the others in `mute`, the colour changing over `motion-reveal`.",
     "The frame stays in the middle of the view (sticky; never higher than `story-top`, under the header) and crossfades to the step's Figure (`motion-crossfade`). A Figure's numbered marks point to what the step's words name.",
     "Under the medium breakpoint (900px), or `stacked`, it is a column of FeatureBlocks, each with its figure under its words, and nothing stays or fades: a narrow page has no room for a frame that waits.",
     "With `lens` (version 3, board 203) the scroll each step takes is used: over the words a counter in mono (`01 / 04`) and a 64px line that fills as the step passes the middle line. Between 15% and 85% of the step its points are lit in turn (FeatureBlock `lit`), and the frame moves in on the lit point's spot, `story-zoom` times, the spot staying where it is on the screen and the rest of the frame dimmed round it (`text` at 24%, from 72px to 200px out), so nothing covers the words the point names; a point with no spot, and the step's start and end, show the whole screen, so the frame changes sides whole. Behind the frame the step's screenshot glows, blurred `story-blur` at `opacity-glow`: the only colour is the pictures'.",
     "The frame is a copy of the steps' figures and hidden from a screen reader, which reads each step with its own figure. Without script the site draws the steps as FeatureBlocks, as today; with reduced motion the frame changes at once, never zooms, and the dimming moves at once."])

add("TryDemo", "Inputs", 650, [
    ("tiles", "{ id: string; src?: string; tone?: string; ratio?: string; title?: string; words: string[] }[]", "The demo's pictures, each with the words it is found by (its tags and the words of its description); 18 to 24 of the demo library's."),
    ("samples", "{ label: string; query: string; swatch?: string; matches?: string[] }[]", "The searches offered as chips: what the chip says, what it types, a colour's Swatch, and, for a search the page cannot work out (a sentence, a colour), the pictures it finds in their order, as the app found them."),
    ("autoplay", "boolean", "Runs the samples once each when it is in view, with a PlayButton at their end. Never under reduced motion."),
    ("placeholder", "string", "As Field: `Try a tag, a word or a sentence`."),
    ("samplesLabel", "string", "Before the chips: `Try`."),
    ("countText", "string", "Under the grid while a search is in the field, `{n}` the pictures found and `{count}` all: `{n} of {count} pictures`."),
    ("allText", "string", "Under the grid with nothing in the field: `24 pictures of the demo library`."),
    ("emptyText", "string", "Under the grid when nothing matches: `No picture here has that word. The app would also search by meaning.`"),
    ("value", "string", "For a still board: the text in the field."),
    ("pauseText", "string", "The button while the samples run: `Pause`."),
    ("playText", "string", "The button once held: `Play`."),
    ("againText", "string", "The button once all have run: `Play again`."),
    ("playing", "'playing' | 'paused' | 'over' | 'idle'", "For a still board: draws the button in that state, with nothing running."),
    ("sample", "number", "For a still board: the chip pressed, its `matches` the answer."),
    ("aria-label", "string", "Names the field: `Search the demo pictures`."),
], """h('div',{style:{width:640}},h(A.TryDemo,{autoplay:true,placeholder:'Try a tag, a word or a sentence',samplesLabel:'Try',countText:'{n} of {count} pictures',allText:'12 pictures of the demo library',emptyText:'Nothing here has that word.','aria-label':'Search the demo pictures',samples:[{label:'tag:armor',query:'tag:armor'},{label:'knight -sketch',query:'knight -sketch'},{label:'a knight at dusk',query:'a knight on a horse at dusk',matches:['t3','t0','t6']},{label:'Warm',query:'#c9b79c',swatch:'#c9b79c',matches:['t4','t10','t2']}],tiles:['#8c7767','#6b7f93','#a59a87','#3f4a55','#c9b79c','#74866d','#5d4b44','#b8c2cc','#927a6a','#2f3a44','#d9cbb4','#7b8f9e'].map(function(t,i){return {id:'t'+i,tone:t,words:[['armor','knight','horse','dusk'],['pose','figure'],['sketch','knight'],['armor','horse','dusk'],['fabric','warm'],['tree','landscape'],['knight','armor','castle'],['sky','landscape'],['portrait','warm'],['armor','night'],['fabric','light'],['sea','landscape']][i]};})}))""",
    "A search to try on the site, over a few pictures of the demo library: samples type themselves in and the grid answers (board 187).",
    ["A large search Field, the samples as Chips under it (the pressed one `filter`, a colour's with its Swatch), and a grid of GridTiles `thumb-md` wide.",
     "A sample types itself into the field, a letter each `motion-type` (40 ms), the field in its focus look while it types; then the grid answers. The pictures found slide to the front in their order (`motion-reveal`), the rest stay, dimmed to `opacity-cut`, so the visitor sees what was left out. The count under it says how many.",
     "What the visitor types is searched at once by words: each word the start of a picture's word, minus leaves out, `tag:` is read past. A sentence or a colour is the app's work, not the page's: a sample carries its answer (`matches`), recorded from the app on the demo library, and the site says so.",
     "With `autoplay` it runs the samples once each when it is in view, 3.6 s apart, and then rests. At the end of the samples stands a PlayButton: Pause answers the search being typed at once and holds; Play goes on with the next one, Play again starts over. The visitor's own search, typed or a chip, holds it too. On a page where something else plays by itself (FeatureTiles) the page lets one of them run at a time. Under reduced motion nothing types itself and nothing slides: the field fills and the grid answers at once.",
     "Without script the site draws the grid still, with the samples as words, and links to the guide's article on searching."])

# Extensions (boards 189 to 200)
add("BlockFrame", "Content", 520, [
    ("title", "string", "The place's title, from the extension's manifest: `Source lookup`."),
    ("viewTitle", "string", "The view's own title, in `mute` after the place's: `3 matches`."),
    ("icon", "IconName", "The extension's icon of the system, from its manifest. Default `extension`."),
    ("iconSrc", "string", "Or the extension's own picture, from its package, through ExtensionIcon; falls back to `icon` if it does not load."),
    ("level", "2 | 3", "3 in a panel (the viewer's info panel), 2 in a tool tab. Default 3."),
    ("state", "'ready' | 'loading' | 'failed' | 'unreachable' | 'needs' | 'off'", "Default `ready`. `loading` with children keeps the last view under a dimmed body; without, three bars."),
    ("stateTitle", "string", "The state's line: `Source lookup could not answer`, `Not reachable`, `Needs something to run`, `Switched off`."),
    ("reason", "string", "Under it in `mute`: the reason, the extension's own message."),
    ("needs", "string", "With `needs`: what to run, as a Snippet to copy (`pip install \"pillow>=10\"`)."),
    ("copyLabel", "string", "The needs Snippet's button, in the app's words. Default `Copy`."),
    ("copiedLabel", "string", "The button's words for two seconds after a copy. Default `Copied`."),
    ("onCopy", "() => void", "The needs Snippet's copy: the app puts the text on the clipboard."),
    ("action", "string", "The state's one button: `Try again`, `Start again`, `Switch on`."),
    ("onAction", "() => void", ""),
    ("menu", "Menu items", "The head's menu, in the place's words: Refresh, Open log, Settings of this extension. Leave out for none (a dialog's frame)."),
    ("menuLabel", "string", "Names the head's menu button: `More for Source lookup`. Default `More`."),
    ("onMenu", "(value: 'refresh' | 'log' | 'settings') => void", ""),
    ("from", "string", "Under the body in `mute`: `From Source lookup`, in a dialog or where the title is not the extension's name."),
    ("panel", "boolean", "Draws it as a raised panel with its own edge, for a tool tab."),
    ("children", "ReactNode", "The view's blocks, drawn by the system's components."),
    ("loadingLabel", "string", "Default `Loading`."),
    ("open", "boolean", "Folds, as a part of the viewer's panel does: the chevron, icon and title become one button with `aria-expanded`, inside the heading; folded, only the head is drawn and the view is not asked for."),
    ("defaultOpen", "boolean", "Folds, open or folded at first, keeping its own state."),
    ("onToggle", "(open: boolean) => void", ""),
    ("summary", "string", "While folded, in `mute` after the title in place of the view's title: `3 matches`, `Not asked yet`."),
], """col(h('div',{style:{width:360}},h(A.BlockFrame,{menu:['Refresh','Open log','Settings of this extension'],menuLabel:'More for Source lookup',title:'Source lookup',defaultOpen:false,summary:'Not asked yet'})),h('div',{style:{width:360}},h(A.BlockFrame,{menu:['Refresh','Open log','Settings of this extension'],menuLabel:'More for Source lookup',title:'Source lookup',viewTitle:'3 matches'},h(A.PropertyList,{items:[{label:'Pixiv',value:'92% · artwork 11872345'},{label:'Danbooru',value:'88% · post 6120012'}]}),h('div',{style:{display:'flex',gap:8}},h(A.Button,{size:'sm',variant:'primary'},'Use this source'),h(A.Button,{size:'sm'},'Not this one')))),h('div',{style:{width:360}},h(A.BlockFrame,{menu:['Refresh','Open log','Settings of this extension'],menuLabel:'More for Source lookup',title:'Source lookup',state:'failed',stateTitle:'Source lookup could not answer',reason:'Timed out after 60 s',action:'Try again'})),h('div',{style:{width:360}},h(A.BlockFrame,{menu:['Refresh','Open log','Settings of this extension'],menuLabel:'More for Source lookup',title:'Source lookup',state:'needs',stateTitle:'Needs something to run',reason:'Python package pillow 10 or later',needs:'pip install "pillow>=10"'})),h('div',{style:{width:360}},h(A.BlockFrame,{menu:['Refresh','Open log','Settings of this extension'],menuLabel:'More for Source lookup',title:'Source lookup',state:'loading'})))""",
    "The app's frame around an extension's view, the same in every place: the head, then the blocks or one of the frame's states.",
    ["Head: the extension's icon, the place's title in `label` weight (level 3) or `title` size (level 2), the view's title after it in `mute`, and an `xs` MenuButton with Refresh, Open log, Settings of this extension.",
     "Body: the view's blocks one under another, `space-3` apart, each drawn by its own component of the system; the frame never styles them.",
     "A state's box is a `status` (Failed an `alert`), and the three bars a `status` named by `loadingLabel`, so a screen reader hears the change.",
     "States in place of the body, each on `raised`: Loading (after `wait-slow`, three bars; a refresh keeps the last view dimmed), Failed (`danger` icon, the reason, Try again), Not reachable (`warn`, Start again or Try again), Needs something (`warn`, the extension's message and each command as a Snippet), Off (`idle`, Switch on).",
     "In the viewer's info panel it folds like every other part (`defaultOpen`, `onToggle`): folded at first, nothing is asked of the extension until it is opened, and its `summary` says what it holds.",
     "A place in a panel is flat on the panel; a tool tab's view takes `panel` to stand as its own surface.",
     "Every press inside waits with its own control busy; the frame itself is never disabled.",
     "The words of the frame and its states are the app's; the title, the view's title, the reason and the blocks are the extension's, shown as they are."])

add("ImageMap", "Content", 380, [
    ("src", "string", "The picture the extension made, from the app's route."),
    ("alt", "string", "Required by the block: what the picture shows."),
    ("width", "number", "The picture's own width in pixels: the hotspots' coordinates are in these."),
    ("height", "number", "The picture's own height in pixels."),
    ("hotspots", "{shape: 'rect' | 'poly', coords: number[], label: string, preview?: string}[]", "Places to press: `rect` `[x1, y1, x2, y2]`, `poly` `[x, y, …]`. `preview`, a CSS background shown over the label in the tooltip: the thumbnail of the file it names, a colour on a board."),
    ("hovered", "number", "For a board: the hotspot under the pointer."),
    ("focused", "number", "For a board: the hotspot with the focus ring."),
    ("onHotspot", "(index: number) => void", "A press, Enter or Space on a hotspot."),
    ("tone", "string", "For a board without a picture: the stage's colour."),
    ("caption", "string", "Under the picture in `mute`."),
    ("zoomLabel", "string", "With `onZoom`: names a quiet xs icon Button with `zoom-in` at the picture's top right, its tooltip too (`View larger`), the last Tab stop after the hotspots; the picture takes the zoom-in pointer."),
    ("onZoom", "() => void", "The zoom button pressed, or the picture pressed outside the hotspots: the place opens the picture whole in a Lightbox. A place that already takes a press on the picture (an image block's `clickable`) keeps that press; only the button opens it."),
    ("zoomOnPicture", "boolean", "Whether a press on the picture outside the hotspots zooms too. Default `true`; `false` where the place takes that press itself (an image block's `clickable`): then only the button opens it."),
    ("children", "ReactNode", "For a board without a picture: drawn on the stage."),
], """h('div',{style:{width:520}},h(A.ImageMap,{zoomLabel:'View larger',onZoom:function(){},width:520,height:300,tone:'linear-gradient(135deg,#d9cbb4,#8c7767)',alt:'Similarity map of 240 files',hovered:1,caption:'240 files by look; each cluster opens its files',hotspots:[{shape:'rect',coords:[40,40,180,140],label:'Armour, 38 files',preview:'#6b7f93'},{shape:'poly',coords:[260,60,400,40,440,160,300,190],label:'Horses, 22 files',preview:'#8c7767'},{shape:'rect',coords:[120,180,260,270],label:'Sketches, 41 files'}]}))""",
    "A picture an extension made, with places on it to press, scaled with the picture.",
    ["The picture fills the place's width and keeps its shape; hotspots scale with it, in the picture's own pixels.",
     "At rest a hotspot is a fine `panel` edge; under the pointer it takes an `accent` edge and a light veil, and a tooltip names it, with the file's preview when it names a file.",
     "Each hotspot is a button, in the order the extension gives them: Tab goes through them, Enter, Space or a click presses, the keyboard's focus is a 3px `accent` edge on its shape. A press on a hotspot does not reach what holds the picture, so the place can take a press on the picture itself.",
     "A picture that may be seen larger (an image block's `zoom`) has a quiet xs `zoom-in` button at its top right (`zoomLabel`, `onZoom`), after the hotspots in the Tab order; a press on the picture outside the hotspots does the same unless the place takes that press itself. It opens a Lightbox.",
     "Never a picture from an outside address: the app serves the extension's bytes from its own route."])

add("Chart", "Content", 900, [
    ("kind", "'bar' | 'line' | 'scatter' | 'heatmap'", "Default `bar`."),
    ("series", "{name: string, points: {x: string | number, y: number, label?: string}[]}[]", "At most 10 series. The first in `chart-1` (`accent`), the next five in `chart-2` to `chart-6`; the seventh to the tenth take the six colours again in a second pass, a line dashed (`chart-dash`) and a bar or a dot hollow (a `stroke-strong` edge in the colour on `panel`), their legend keys hollow too."),
    ("cells", "{x: string, y: string, v: number}[]", "A heatmap's cells, shaded by `v` in `chart-1`."),
    ("title", "string", "Above, in `label` weight."),
    ("xLabel", "string", "Names the x axis in the table."),
    ("yLabel", "string", "Names the y axis, under the chart and in the table."),
    ("height", "number", "Default 240."),
    ("width", "number", "The width before it is measured; it then fills its place."),
    ("focus", "{series: number, point: number}", "For a board: the point with the focus, its value drawn beside it."),
    ("asTable", "boolean", "Shows the numbers as a Table; the head's button turns it."),
    ("onTable", "(table: boolean) => void", ""),
    ("tableLabel", "string", "Default `Show as table`."),
    ("labels", "{series?: string, row?: string, value?: string, x?: string, y?: string}", "The names of the table's columns when the axes have none: over the series, a heatmap's rows and values, x and y."),
    ("stacked", "boolean", "A bar chart's series on top of each other, not side by side."),
    ("formatX", "(x: string | number) => string", "An x as it is written under the plot and in the table: a date, a number in the owner's language."),
    ("formatY", "(y: number) => string", "A value as it is written at the gridlines, beside a mark and in the table."),
    ("pointName", "(series: string, x: string, y: string) => string", "A mark's name for a screen reader, from its series, its x and its value as written. Default `x: y`."),
    ("onPoint", "(at: {series: number, point: number}) => void", "A press, Enter or Space on a mark; of a heatmap, series 0 and the cell's index."),
    ("aria-label", "string", "What the chart shows, for screen readers."),
], """col(h('div',{style:{width:560}},h(A.Chart,{kind:'bar',title:'Files added a month',yLabel:'Files',focus:{series:0,point:4},series:[{name:'Added',points:[{x:'Jul',y:420},{x:'Aug',y:610},{x:'Sep',y:380},{x:'Oct',y:900},{x:'Nov',y:1240},{x:'Dec',y:520}]},{name:'Tagged',points:[{x:'Jul',y:300},{x:'Aug',y:540},{x:'Sep',y:350},{x:'Oct',y:610},{x:'Nov',y:980},{x:'Dec',y:400}]}]})),h('div',{style:{width:560}},h(A.Chart,{kind:'line',title:'Tags answered a week, by tagger',height:200,focus:{series:7,point:3},series:['WD','PixAI','Faces','Places','Styles','Colours','Moods','Eras'].map(function(n,i){return {name:n,points:[0,1,2,3,4,5].map(function(k){return {x:k+1,y:20+((i*13+k*(9+i))%60)};})};})})),h('div',{style:{width:560}},h(A.Chart,{kind:'heatmap',title:'When you collect',height:180,cells:['Mon','Tue','Wed','Thu','Fri','Sat','Sun'].reduce(function(a,d,i){return a.concat(['Morning','Afternoon','Evening'].map(function(t,j){return {x:d,y:t,v:(i*7+j*5)%11};}));},[])})))""",
    "A chart from an extension's numbers, in the system's colours: bar, line, scatter or heatmap, with Show as table.",
    ["Marks from the chart palette, `chart-1` (the `accent`) to `chart-6`, checked for contrast in both themes; the first series leads, others quieter. A heatmap shades one colour by value.",
     "Past six series the colours are not stretched into more hues that could not be told apart: series 7 to 10 take `chart-1` to `chart-4` again with a second encoding, a dashed line (`chart-dash`) and a hollow mark, its edge `stroke-strong` in the colour on `panel`; the legend draws their keys hollow, and the table and each mark's name say the series by name, so no series rests on colour alone.",
     "Fine dashed gridlines in `line`, the axis in `mute`, ticks in mono 11; ticks drop as the place narrows (one every 56 px at most). A bar chart stands on bands; a line or a scatter whose every x is a number stands on a scale of numbers, with its ticks; the scale goes below 0 only for a value under it. `stacked` puts a bar chart's series on top of each other.",
     "A legend in the head when there is more than one series; values are drawn only on the point with the focus or under the pointer.",
     "Tab stops on one mark, the first or the one that last had the focus; Left and Right go along a series, Up and Down between series (in a heatmap, along its row and its column). Every mark names its value (`pointName`); Show as table gives the same numbers as a Table, for reading and copying.",
     "A press, Enter or Space on a mark tells the place (`onPoint`): a point naming a file opens it; one with an action sends it. No animation.",
     "The words are the app's: the button, the table's column names (`labels`) and the values as written (`formatX`, `formatY`)."])

add("CanvasFrame", "Content", 300, [
    ("children", "ReactNode", "On a board, a picture of the extension's component; in the app, its sandboxed iframe."),
    ("height", "number", "The component's height in px, 40 to 2,000. Default 320."),
    ("from", "string", "The extension's name, shown in the corner while the pointer is over it."),
    ("hovered", "boolean", "For a board: the pointer over it."),
    ("focused", "boolean", "The focus is inside: the `ring` on its edge."),
    ("escapeHint", "string", "While focused, bottom left: `Esc gives the focus back`."),
    ("resizing", "boolean", "For a board: the component asked past the place's limit; a `warn` line at the foot."),
], """row(h('div',{style:{width:300}},h(A.CanvasFrame,{height:180,from:'Gesture timer',hovered:true},h('div',{style:{position:'absolute',inset:0,background:'#2f3a44',color:'#fff',display:'grid',placeItems:'center',fontSize:40,fontFamily:'Geist Mono'}},'0:28'))),h('div',{style:{width:300}},h(A.CanvasFrame,{height:180,from:'Gesture timer',focused:true,escapeHint:'Esc gives the focus back'},h('div',{style:{position:'absolute',inset:0,background:'#e9e4dc',display:'grid',placeItems:'center'}},'Compare'))))""",
    "The frame around an extension's own canvas component: the one place a picture is not drawn by the system.",
    ["A fine `line` edge and `radius-md` round content the system did not draw; nothing of the app sits on it but the corner name.",
     "The extension's name in the bottom right corner while the pointer is over it, so the owner always knows whose it is.",
     "The focus inside rings the frame; keys stay in it until Escape, which gives the focus back to the place (said bottom left while focused).",
     "It grows only to the place's limit; past it, a `warn` line at the foot and the component scrolls in itself."])

add("PermissionList", "Inputs", 980, [
    ("groups", "{title: string, items: Permission[], open?: boolean}[]", "Grouped: What it is given, What it may read, What it may change, Where it shows, What it hears. A Permission is `{id, label, line?, kind?, granted?, always?, added?, warn?}`; `kind` is `give`, `write`, `place` or `event`; `warn` marks one the profile asks with a warning (paths, the files themselves, the place). `open` sets a group's fold at first in a long list."),
    ("words", "{newLabel, givenLabel, allLabel, moreLabel, noneLabel}", "Its words in the app's language, in one object: `newLabel` the mark of a permission added (`New`); `givenLabel(given, of)` a group's count in a long list (`n of m given`); `allLabel(group)` the group tick's name, a whole sentence with the group's title (`All of <group>`); `moreLabel(n)` the button under an open group's rows that need a decision (`Show the other n`); `noneLabel` said when nothing matches the find field (`No permission matches`). Each defaults to the English in brackets on a board."),
    ("summary", "string", "One line over the list, from the screen: how many are asked, how many are new, how many may change the library, how many are off. Give it whenever the list folds."),
    ("foldAt", "number", "More rows than this and the groups fold. Default 12."),
    ("findLabel", "string", "With it, a long list has a search Field over it (its name and placeholder), matching label, name and line; groups with a match open while it is typed in."),
    ("defaultQuery", "string", "Text in the find field at first, for a board."),
    ("readOnly", "boolean", "A check or a cross in place of each Checkbox, for a list to read (the extension's Overview)."),
    ("onChange", "(id: string, granted: boolean) => void", "Called once per permission, also for each one a group tick changes."),
    ("aria-label", "string", ""),
], """col(h('div',{style:{width:520}},h(A.PermissionList,{'aria-label':'Permissions',groups:[{title:'What it is given',items:[{id:'file.thumbnail',label:'Thumbnails',line:'A 256 px picture of each file it is called for'},{id:'file.md5',label:'Checksums',line:'The MD5 of each file, to look it up'},{id:'file.path',label:'Paths on disk',line:'Where each file is on this computer',granted:false}]},{title:'What it may change',items:[{id:'sources.claim',label:'Add sources',line:'Where a file came from, as a step you can undo',kind:'write'},{id:'tags.add',label:'Add tags',line:'Tags on the files it is called for',kind:'write',added:true}]},{title:'Where it shows',items:[{id:'ui.viewer',label:'A part of the viewer',kind:'place',always:true}]}]})),h('div',{style:{width:520}},h(A.PermissionList,{'aria-label':'What Source lookup asks for',summary:'21 asked: 3 may change your library, 3 are off until you tick them, 1 is new.',findLabel:'Find a permission',groups:[{title:'What it is given',items:[{id:'file.facts',label:'The facts of each file',line:'Name, kind, size, dates, tags',always:true},{id:'file.md5',label:'Checksums',line:'The MD5 of each file'},{id:'file.sources',label:'Sources',line:'Where each file came from'},{id:'file.metadata',label:'Metadata',line:'EXIF, XMP, IPTC, without the place'},{id:'file.location',label:'Location',line:'The position and place names',granted:false,warn:true},{id:'file.description',label:'Descriptions',line:'What the local model wrote'},{id:'file.note',label:'Notes',line:'Your note on each file'},{id:'file.thumbnail',label:'Thumbnails',line:'A 512 px picture of each file'},{id:'file.preview',label:'Previews',line:'Up to 2048 px, made for it'},{id:'file.path',label:'Paths on disk',line:'Where each file is on this computer',granted:false,warn:true},{id:'file.bytes',label:'The files themselves',line:'The original, one file a call',granted:false,warn:true}]},{title:'What it may read',items:[{id:'library.read',label:'Search the library',line:'Search, tags, similar pictures, details'}]},{title:'What it may change',items:[{id:'sources.claim',label:'Add sources',line:'Kept as results you can remove',kind:'write'},{id:'tags.add',label:'Add tags',line:'One step you can undo',kind:'write'},{id:'tags.remove',label:'Remove tags',line:'One step you can undo',kind:'write',added:true}]},{title:'Where it shows',items:[{id:'ui.viewer',label:'A part of the viewer'},{id:'ui.tab',label:'A tool tab'},{id:'ui.command',label:'Commands in the menus'},{id:'ui.settings',label:'Its settings'}]},{title:'What it hears',items:[{id:'events.files',label:'Files added and changed'},{id:'events.tags',label:'Tags changed'}]}]})))""",
    "What an extension asks for: each permission ticked or not, with what it gives or allows, its name in mono; a long list folds into groups.",
    ["Each row: a Checkbox, the label, the line in `mute` under it, the permission's name in mono at the end.",
     "A write (what the extension may change in the library) carries the pencil in `warn` before its label; one asked with a warning carries the alert; a permission an update adds is on `raised` with a `warn` bar and a `New` pill.",
     "Up to `foldAt` rows (12) the list shows whole. Past it each group is one row between hairlines: its tick for all (ticked, mixed or not), the title as a fold, `n of m given` at the right. A group opens by itself when it holds a write, a warned or a new permission, and shows only those rows, with `Show the other n` under them: what needs a decision is in sight, the routine rest is one line or one button away.",
     "A long list has the `summary` over it, and a search Field with `findLabel`; while it is typed in, only matching rows show, in their groups, open.",
     "Ticked by default as the profile says; always given ones are disabled and ticked, and a group's tick leaves them alone. `readOnly` shows the grant as checks and crosses.",
     "Groups in the order: What it is given, What it may read, What it may change, Where it shows, What it hears. The update review lists only what an update adds, in the same groups, each marked New; a long one folds too, with its summary."])

add("Prose", "Content", 200, [
    ("children", "ComponentChildren", "Paragraphs and lists: `p`, `ul`, `ol`, `li`, `strong`, `em`, `code`, `a`; never raw HTML from elsewhere."),
    ("variant", "'body' | 'reading'", "`body` (13/20) by default; `reading` (15/24) for a long text in its own tab."),
    ("muted", "boolean", "In `mute`, for a note under something else."),
    ("as", "'p' | 'div'", "`div` (default) for parsed paragraphs and lists; `p` for one plain paragraph, so the text is not a paragraph inside a box."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:16,maxWidth:520}},h(A.Prose,null,h('p',null,'Found on ',h('strong',null,'pixiv'),', posted 2021.'),h('ul',null,h('li',null,'Match ',h('code',null,'91 %')),h('li',null,h('a',{href:'#'},'See the post')))),h(A.Prose,{variant:'reading'},h('p',null,'A longer text read in its own tab, in reading type.')),h(A.Prose,{muted:true},h('p',null,'Checked a minute ago.')))""",
    "Running text written by someone else: an extension's text block, drawn from a small Markdown subset the app parsed.",
    ["Paragraphs and lists only, with bold, italic, inline code and links; the app parses the subset and draws the elements, never HTML it was handed.",
     "Body type (13/20) by default; `reading` (15/24) where a text is read at length, in a tab. Paragraphs and list items `space-2` apart; lists indented 24 px.",
     "Inline code on `raised` with `radius-sm`, mono 12; a link in the text's colour, underlined. Long words and addresses wrap anywhere.",
     "`muted` for a note under something else. A heading is Heading, a value to copy is Snippet, label and value pairs are PropertyList."])

add("ExtensionIcon", "Content", 170, [
    ("name", "IconName", "An icon of the system, by name, as the manifest's `icon` names it. Default `extension`; also the fallback when `src` fails."),
    ("src", "string", "The extension's own picture, when the manifest's `icon` is `{\"file\"}`: SVG or PNG from its package, checked by the app and served from the app's own route, never an outside address."),
    ("size", "16 | 20 | 24 | 32 | 48 | 64", "16 in a row, a menu and a frame's head; 32 on the extension's page, in a review and in Installed's list; 48 on a card of the catalogue; 64 on a large card of Discover's gallery (board 225). Default 16."),
    ("failed", "boolean", "For a board: the picture failed the app's check or did not load, so the system's icon is shown."),
    ("label", "string", "Alternative text; without it the mark is decorative, as the name always stands beside it."),
    ("title", "string", "Tooltip, for a board's note."),
], """col(row(h(A.ExtensionIcon,{name:'search'}),h(A.ExtensionIcon,{name:'search',size:24}),h(A.ExtensionIcon,{name:'search',size:32}),h(A.ExtensionIcon,{name:'search',size:48})),row(h(A.ExtensionIcon,{src:'data:image/svg+xml;base64,PHN2ZyB4bWxucz0naHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmcnIHZpZXdCb3g9JzAgMCA2NCA2NCc+PHJlY3Qgd2lkdGg9JzY0JyBoZWlnaHQ9JzY0JyByeD0nMTQnIGZpbGw9JyMxZjVmOGInLz48Y2lyY2xlIGN4PSczMicgY3k9JzM0JyByPScxNycgZmlsbD0nbm9uZScgc3Ryb2tlPScjZmZmJyBzdHJva2Utd2lkdGg9JzUnLz48cGF0aCBkPSdNMzIgMjR2MTBsNyA1JyBzdHJva2U9JyNmZmIzNDcnIHN0cm9rZS13aWR0aD0nNScgZmlsbD0nbm9uZScgc3Ryb2tlLWxpbmVjYXA9J3JvdW5kJy8+PHBhdGggZD0nTTI3IDEyaDEwJyBzdHJva2U9JyNmZmYnIHN0cm9rZS13aWR0aD0nNScgc3Ryb2tlLWxpbmVjYXA9J3JvdW5kJy8+PC9zdmc+'}),h(A.ExtensionIcon,{src:'data:image/svg+xml;base64,PHN2ZyB4bWxucz0naHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmcnIHZpZXdCb3g9JzAgMCA2NCA2NCc+PHJlY3Qgd2lkdGg9JzY0JyBoZWlnaHQ9JzY0JyByeD0nMTQnIGZpbGw9JyMxZjVmOGInLz48Y2lyY2xlIGN4PSczMicgY3k9JzM0JyByPScxNycgZmlsbD0nbm9uZScgc3Ryb2tlPScjZmZmJyBzdHJva2Utd2lkdGg9JzUnLz48cGF0aCBkPSdNMzIgMjR2MTBsNyA1JyBzdHJva2U9JyNmZmIzNDcnIHN0cm9rZS13aWR0aD0nNScgZmlsbD0nbm9uZScgc3Ryb2tlLWxpbmVjYXA9J3JvdW5kJy8+PHBhdGggZD0nTTI3IDEyaDEwJyBzdHJva2U9JyNmZmYnIHN0cm9rZS13aWR0aD0nNScgc3Ryb2tlLWxpbmVjYXA9J3JvdW5kJy8+PC9zdmc+',size:24}),h(A.ExtensionIcon,{src:'data:image/svg+xml;base64,PHN2ZyB4bWxucz0naHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmcnIHZpZXdCb3g9JzAgMCA2NCA2NCc+PHJlY3Qgd2lkdGg9JzY0JyBoZWlnaHQ9JzY0JyByeD0nMTQnIGZpbGw9JyMxZjVmOGInLz48Y2lyY2xlIGN4PSczMicgY3k9JzM0JyByPScxNycgZmlsbD0nbm9uZScgc3Ryb2tlPScjZmZmJyBzdHJva2Utd2lkdGg9JzUnLz48cGF0aCBkPSdNMzIgMjR2MTBsNyA1JyBzdHJva2U9JyNmZmIzNDcnIHN0cm9rZS13aWR0aD0nNScgZmlsbD0nbm9uZScgc3Ryb2tlLWxpbmVjYXA9J3JvdW5kJy8+PHBhdGggZD0nTTI3IDEyaDEwJyBzdHJva2U9JyNmZmYnIHN0cm9rZS13aWR0aD0nNScgc3Ryb2tlLWxpbmVjYXA9J3JvdW5kJy8+PC9zdmc+',size:32}),h(A.ExtensionIcon,{src:'data:image/svg+xml;base64,PHN2ZyB4bWxucz0naHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmcnIHZpZXdCb3g9JzAgMCA2NCA2NCc+PHJlY3Qgd2lkdGg9JzY0JyBoZWlnaHQ9JzY0JyByeD0nMTQnIGZpbGw9JyMxZjVmOGInLz48Y2lyY2xlIGN4PSczMicgY3k9JzM0JyByPScxNycgZmlsbD0nbm9uZScgc3Ryb2tlPScjZmZmJyBzdHJva2Utd2lkdGg9JzUnLz48cGF0aCBkPSdNMzIgMjR2MTBsNyA1JyBzdHJva2U9JyNmZmIzNDcnIHN0cm9rZS13aWR0aD0nNScgZmlsbD0nbm9uZScgc3Ryb2tlLWxpbmVjYXA9J3JvdW5kJy8+PHBhdGggZD0nTTI3IDEyaDEwJyBzdHJva2U9JyNmZmYnIHN0cm9rZS13aWR0aD0nNScgc3Ryb2tlLWxpbmVjYXA9J3JvdW5kJy8+PC9zdmc+',size:48})),row(h(A.ExtensionIcon,{name:'brush',src:'data:image/svg+xml;base64,PHN2ZyB4bWxucz0naHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmcnIHZpZXdCb3g9JzAgMCA2NCA2NCc+PHJlY3Qgd2lkdGg9JzY0JyBoZWlnaHQ9JzY0JyByeD0nMTQnIGZpbGw9JyMxZjVmOGInLz48Y2lyY2xlIGN4PSczMicgY3k9JzM0JyByPScxNycgZmlsbD0nbm9uZScgc3Ryb2tlPScjZmZmJyBzdHJva2Utd2lkdGg9JzUnLz48cGF0aCBkPSdNMzIgMjR2MTBsNyA1JyBzdHJva2U9JyNmZmIzNDcnIHN0cm9rZS13aWR0aD0nNScgZmlsbD0nbm9uZScgc3Ryb2tlLWxpbmVjYXA9J3JvdW5kJy8+PHBhdGggZD0nTTI3IDEyaDEwJyBzdHJva2U9JyNmZmYnIHN0cm9rZS13aWR0aD0nNScgc3Ryb2tlLWxpbmVjYXA9J3JvdW5kJy8+PC9zdmc+',failed:true,size:32}),h('span',{style:{color:'var(--mute)'}},'A picture that fails its check: the system icon it names')))""",
    "An extension's mark wherever the extension is named: an icon of the system, or the extension's own picture.",
    ["The manifest's `icon` is a name of the system's icons, or `{\"file\": \"icon.svg\"}`, a picture in its package (SVG or PNG, square, at most 64 KiB, a PNG at least 128 px), signed with its other files.",
     "Only where the extension as a whole is named: the extensions list, the review before an install or an update, its page, a BlockFrame's head, the catalogue. Its commands, menu entries and the icons inside its views stay icons of the system, so menus and panels keep one look.",
     "16 and 20 px: the mark alone, in line with the name. 24 px and up: on a `radius-sm` tile, `chip` behind an icon of the system, `panel` with a `line` hairline behind a picture, so a row of marks lines up and a white picture still has an edge.",
     "The app draws a picture as an image, never inline: an SVG with a script, an outside reference or `foreignObject` fails the app's check. A picture that fails or does not load shows the system's icon the manifest also names (`extension` when none).",
     "Decorative beside the name; give `label` only where the mark stands alone."])

add("TrustMark", "Content", 150, [
    ("level", "'unsigned' | 'signed' | 'verified' | 'verified-publisher' | 'reviewed' | 'refused' | 'revoked'", "Default `unsigned`. `verified-publisher` is `verified` under the marketplace index's own word, so Go passes the index's level as it is. `revoked`: the version or its key was revoked by the marketplace; it replaces the level wherever the installed one is named (board 211)."),
    ("detail", "string", "After the level in `mute`: the key's fingerprint, the publisher's name, the version reviewed."),
    ("mono", "boolean", "The detail in mono, for a fingerprint."),
    ("label", "string", "Replaces the level's word, for another language."),
    ("title", "string", "Tooltip: what the level means, in one line."),
], """row(h(A.TrustMark,{level:'unsigned'}),h(A.TrustMark,{level:'signed',detail:'K7QX 2MFA 9D3B',mono:true}),h(A.TrustMark,{level:'verified',detail:'smidja'}),h(A.TrustMark,{level:'reviewed',detail:'0.3.0'}),h(A.TrustMark,{level:'refused'}),h(A.TrustMark,{level:'revoked',detail:'0.4.1'}))""",
    "How much is known of who made an extension: the one mark wherever an extension is named.",
    ["Not signed (`warn` alert icon on `raised`), Signed (a key, the fingerprint in mono), Verified publisher (a shield, on `chip`), Reviewed (a check in `ok`, on `chip`), Signed by someone else (`danger` outline, an update refused), Revoked (`danger` outline with the alert icon: the marketplace revoked this version or its key, board 211).",
     "A level says who made the tool, never that it is good: its tooltip says what the level means in one line.",
     "Shown in the extensions list, the review before an install, the extension's page, and in the marketplace on each ExtensionCard, each version and each update (boards 206 to 211).",
     "A static source (a publisher's own mirror of the marketplace's read routes) gives at most Signed: Verified publisher and Reviewed come only from the smidja marketplace, which checked them. A level belongs to a version, never to an extension as a whole."])

add("Chooser", "Inputs", 900, [
    ("pick", "'folder' | 'file'", "What is chosen: a library folder (only folders are listed), or a library file (folders to open, then files). Default `folder`."),
    ("crumbs", "string[]", "Where it is, from the top of what may be seen (`Rule engine may see`, or the library), to the folder open: Breadcrumbs."),
    ("onNavigate", "(index: number) => void", "A crumb pressed: go to that folder."),
    ("badge", "string", "At the end of the path, as text the screen formatted: `1,284 pictures`, `14 folders`."),
    ("items", "{key, name, kind?, count?, detail?, src?, tint?, muted?, title?}[]", "The rows Go sent, in its order: `kind` `folder` (the default) or `file`; `count` at the right in mono (a folder's pictures); `detail` in `mute` after the name (a found row's folder while finding); `src` a file's thumbnail (24 px), `tint` `cool` or `warm` its place while it loads; `title` the whole path. Only what the extension may see and nothing the never-send rules hold back: the chooser never filters."),
    ("value", "string", "The key of the row picked: the `chip` fill and the 3px bar, as a current SidebarRow."),
    ("onPick", "(key: string) => void", "A row clicked, or the pick moved by the keys."),
    ("onOpen", "(key: string) => void", "A folder opened: double-click, Right, or Enter when files are chosen."),
    ("onUp", "() => void", "Left or Backspace in the rows: the folder above, never above the top crumb."),
    ("onChoose", "(key: string) => void", "Enter on a file (files) or on a folder (folders), or a file double-clicked: the same as the Dialog's confirm."),
    ("findLabel", "string", "With it, a find Field beside the path (its name and placeholder): `Find in anatomy`. Go finds by name below the open folder, within what may be seen, and sends the rows with `detail`. Give it wherever the library is large."),
    ("query", "string", "The words in the find field."),
    ("onQuery", "(text: string) => void", "The find field typed in; Escape in it with words clears them, and only then does it close the dialog."),
    ("state", "'ready' | 'loading' | 'empty' | 'none' | 'failed'", "In place of the rows: `loading` the first read past `wait-slow` (a Status), `empty` (no folders or files here), `none` (nothing found), `failed` (LoadFailed with Try again). Default `ready`; no rows is `empty`."),
    ("words", "{path, list, loading, empty, emptyDetail, none, noneDetail, failed, failedDetail, retry}", "Its words in the app's language, in one object; each defaults to the English of the boards."),
    ("onRetry", "() => void", "Try again, in the `failed` state."),
    ("note", "string", "One line under the rows in `mute`: what is held to, `Only the folders Rule engine may see. Files your never-send rules hold back are not shown.`"),
    ("rows", "number", "Rows in view before the list scrolls. Default 9."),
    ("aria-label", "string", "What is chosen, as the field's label: `Folder`."),
], """(function(){function ch(props){return h(A.Dialog,{title:props.title,confirm:'Choose',width:560,from:'For Rule engine',confirmDisabled:props.off},h(A.Chooser,props.c));}
return col(ch({title:'Choose a folder',c:{pick:'folder','aria-label':'Folder',crumbs:['Rule engine may see','Refs','anatomy'],badge:'6 folders',findLabel:'Find in anatomy',value:'hands',rows:6,note:'Only the folders Rule engine may see. Files your never-send rules hold back are not shown.',items:[{key:'arms',name:'arms',count:'212'},{key:'feet',name:'feet',count:'96'},{key:'hands',name:'hands',count:'1,284'},{key:'heads',name:'heads',count:'640'},{key:'skeleton',name:'skeleton',count:'58'},{key:'torso',name:'torso',count:'301'}]}}),
ch({title:'Choose a picture',off:true,c:{pick:'file','aria-label':'Picture',crumbs:['Rule engine may see','Refs','anatomy','hands'],badge:'1,284 pictures',findLabel:'Find in hands',value:'h3',rows:5,items:[{key:'grip',name:'grip studies',count:'48'},{key:'h1',name:'hand-study-01.jpg',kind:'file',tint:'warm'},{key:'h2',name:'hand-study-02.jpg',kind:'file'},{key:'h3',name:'hand-study-03.jpg',kind:'file',tint:'warm'},{key:'h4',name:'hand-study-04.png',kind:'file'}]}}),
row(h('div',{style:{width:300}},h(A.Chooser,{crumbs:['Refs','empty'],rows:3,items:[]})),h('div',{style:{width:300}},h(A.Chooser,{crumbs:['Refs','anatomy'],rows:3,state:'loading'})),h('div',{style:{width:300}},h(A.Chooser,{crumbs:['Refs','anatomy'],rows:3,state:'failed',words:{failedDetail:'The disk J: is not connected.'}}))));})()""",
    "The app's chooser of a library folder or a library file, for an extension's folder and file fields: drawn in a Dialog, from the system's parts, held to what the extension may see.",
    ["One component for both: what differs is only what may be chosen (`pick`). Folders: only folders are listed, Choose takes the one picked, or the open folder when none is. Files: folders first (to open), then the files with their thumbnails (the browser's own, as in the grid); Choose is off until a file is picked.",
     "Top: the path as Breadcrumbs from the top of what may be seen (the extension's scope, several folders as its first level), the count as its badge; beside it a find Field where the library is large. Below: the rows as SidebarRows on a `panel` box with a hairline, `row` tall, the picked one as `current` (the `chip` fill and the 3px bar); under them one `mute` line saying what the chooser is held to.",
     "Go sends the rows a page at a time and the screen draws only those in view (a large folder or a large find); the chooser never filters what it was sent. Nothing outside the extension's scope and nothing the never-send rules hold back (while they apply to that extension, Settings › Privacy) is ever listed, counted or found.",
     "Keys as Windows Explorer's list. One Tab stop in the rows (the picked row, else the first); the order: path, find, rows, then the Dialog's Cancel and Choose. Up, Down, Home, End, Page Up, Page Down move the pick; Right opens a folder, Left or Backspace goes up; Enter on a folder opens it when files are chosen and chooses it when folders are; Enter on a file chooses it; letters jump to the next name that starts with them; Ctrl+F goes to the find field, Down from it to the rows; Escape clears the find words first, then cancels. The focus ring in the rows is `ring-inset`, as in any box that scrolls.",
     "States in place of the rows: loading (a Status), only for the first read and only past `wait-slow`: going to another folder or finding keeps the old rows until the new replace them; empty (EmptyState: No folders here, No files here), nothing found, failed (LoadFailed with Try again).",
     "The field it fills is a Field with a fill Picker as its `control`: the path chosen, in mono, or the `placeholder` in `mute`; the dialog opens with the field's folder open and its value picked, and the focus returns to the Picker when it closes. Adding an extension from a file or a folder anywhere on disk is not this: that is the system's dialog (board 205)."])

add("ExtensionCard", "Content", 820, [
    ("name", "string", "The extension's title in the app's language, from the index; its press opens the extension's page (`onOpen`), and that press covers the whole card."),
    ("publisher", "string", "The publisher's name, after it in `mute`."),
    ("source", "string", "Where it is listed, after the publisher: `smidja marketplace`, `smidja-explorer-extensions`. Give it while more than one source is switched on."),
    ("summary", "string", "One line of what it does (the index's `about`, cut): two lines at most on a card, one on a row."),
    ("icon", "IconName", "As ExtensionIcon `name`: the index's `icon`, also the fallback of `src`."),
    ("src", "string", "As ExtensionIcon `src`: its own picture, read from the index's `iconUrl` and checked against `iconSha256`, served from the app's own route."),
    ("level", "TrustMark level", "The level of the version it would install (the newest the owner may install): a TrustMark."),
    ("levelLabel", "string", "The level's word in the app's language, as TrustMark `label`; without it the system's English word."),
    ("levelDetail", "string", "After the level: the version reviewed, the publisher verified."),
    ("levelTitle", "string", "What the level means, in one line: the TrustMark's tooltip."),
    ("state", "'none' | 'installed' | 'update' | 'revoked' | 'below' | 'needs' | 'off' | 'failed'", "How it stands on this computer, as a Status after the level: `installed` (`ok`), `update` (an update to review, the download icon), `revoked` (`danger`: the installed version was revoked), `below` (`warn`: under the least level set), `needs` (`warn`: needs a newer smidja explorer), `off` (`idle`: switched off, where no switch is drawn), `failed` (`danger`: stopped after failing, `list`). Default `none`: nothing drawn."),
    ("stateLabel", "string", "The state's words: `Installed`, `0.2.0 to review`, `0.4.1 revoked`, `Below your least level`, `Needs smidja explorer 1.6`."),
    ("action", "string", "One quiet button at the foot: `Install`, `Update`, `Open`. Its press never installs: it opens the review."),
    ("actionState", "{ disabled?: boolean; reason?: string; busy?: boolean }", "As Banner: disabled with its reason (below the least level), or busy while the package downloads."),
    ("onAction", "() => void", ""),
    ("onOpen", "() => void", "The name pressed, or Enter on it: the extension's page."),
    ("layout", "'card' | 'row' | 'list'", "`card` (default) in Discover's grid; `row`, one line, in Discover under 720 px and in a list of results; `list`, Installed's row (board 224): the mark at 32, the name over publisher and version, the line, a Status only when something waits (an update, a failure, a revoked version), the `toggle` and Open."),
    ("size", "'md' | 'lg'", "Card only. `lg` (board 225): Discover's gallery: the mark at 64, the name at 15 px, `space-4` inside, and `asks` under the line. Default `md`."),
    ("asks", "(string | { icon?: IconName; label: string })[]", "`lg` only: what it asks for at a glance, from its manifest's permissions, two or three short items in `mute` with an icon each: `Reads file facts`, `Reaches saucenao.com`, `Adds tags`. The full list stays on its page and in the review."),
    ("version", "string", "The installed version, after the publisher (`list`)."),
    ("toggle", "{ checked: boolean; label: string; onChange?: (on: boolean) => void; disabled?: boolean; reason?: string }", "`list` only: the extension's own on and off, a Switch before Open, named by `label` (`Source lookup on`). Off, the row is `muted`."),
    ("muted", "boolean", "Name and line in `mute`: listed, but cannot be installed here (`needs`); on `list`, an extension switched off."),
    ("focus", "boolean", "For a board: the ring, as when the name has the keyboard's focus."),
    ("failed", "boolean", "For a board: its picture failed the app's check, the system icon is shown."),
], """(function(){var dl='data:image/svg+xml;base64,PHN2ZyB4bWxucz0naHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmcnIHZpZXdCb3g9JzAgMCA2NCA2NCc+PHJlY3Qgd2lkdGg9JzY0JyBoZWlnaHQ9JzY0JyByeD0nMTQnIGZpbGw9JyMxZjVmOGInLz48Y2lyY2xlIGN4PSczMicgY3k9JzM0JyByPScxNycgZmlsbD0nbm9uZScgc3Ryb2tlPScjZmZmJyBzdHJva2Utd2lkdGg9JzUnLz48cGF0aCBkPSdNMzIgMjR2MTBsNyA1JyBzdHJva2U9JyNmZmIzNDcnIHN0cm9rZS13aWR0aD0nNScgZmlsbD0nbm9uZScgc3Ryb2tlLWxpbmVjYXA9J3JvdW5kJy8+PHBhdGggZD0nTTI3IDEyaDEwJyBzdHJva2U9JyNmZmYnIHN0cm9rZS13aWR0aD0nNScgc3Ryb2tlLWxpbmVjYXA9J3JvdW5kJy8+PC9zdmc+';
function grid(){return h.apply(null,['div',{style:{display:'grid',gridTemplateColumns:'repeat(3, minmax(0, 1fr))',gap:12,width:'100%'}}].concat([].slice.call(arguments)));}
return col(grid(h(A.ExtensionCard,{name:'Tag translator',publisher:'Kana Works',source:'smidja marketplace',icon:'book',summary:'Turns Japanese, Chinese and Korean raw tags from sidecars into your tag names.',level:'reviewed',levelDetail:'1.2.0',action:'Install',focus:true}),
h(A.ExtensionCard,{name:'Source lookup',publisher:'smidja',source:'smidja marketplace',icon:'search',summary:'Looks pictures up on SauceNAO and suggests their post and artist.',level:'reviewed',levelDetail:'0.2.0',state:'update',stateLabel:'0.2.0 to review',action:'Update'}),
h(A.ExtensionCard,{name:'Gesture timer',publisher:'Linework Studio',source:'smidja-explorer-extensions',src:dl,icon:'brush',summary:'Shows pictures one after another for gesture drawing, with a timer you set.',level:'signed',levelDetail:'Q3MV 8TZA',state:'installed',stateLabel:'Installed',action:'Open'})),
h('div',{style:{display:'grid',gridTemplateColumns:'repeat(2, minmax(0, 1fr))',gap:16,width:'100%'}},h(A.ExtensionCard,{size:'lg',name:'Source lookup',publisher:'smidja',icon:'search',summary:'Finds where a picture came from and suggests its post and artist.',asks:[{icon:'eye',label:'Sends a small copy to saucenao.com'},{icon:'tag',label:'Adds tags'}],level:'reviewed',levelDetail:'0.2.0',action:'Install'}),h(A.ExtensionCard,{size:'lg',name:'Gesture timer',publisher:'Linework Studio',src:dl,icon:'brush',summary:'Shows pictures one after another for gesture drawing.',asks:[{icon:'images',label:'Reads the pictures you pick'}],level:'signed',levelDetail:'Q3MV 8TZA',state:'installed',stateLabel:'Installed',action:'Open'})),
h('div',{style:{display:'flex',flexDirection:'column',gap:4,width:'100%'}},h(A.ExtensionCard,{layout:'list',name:'Source lookup',publisher:'smidja',version:'0.1.0',icon:'search',summary:'Finds where a picture came from.',state:'update',stateLabel:'0.2.0 waiting',toggle:{checked:true,label:'Source lookup on'},action:'Open'}),h(A.ExtensionCard,{layout:'list',name:'Tag translator',publisher:'Kana Works',version:'1.2.0',icon:'book',summary:'Turns raw tags into your tag names.',muted:true,toggle:{checked:false,label:'Tag translator on'},action:'Open'})),
grid(h(A.ExtensionCard,{name:'Wayback',publisher:'archive-tools',icon:'bookmark',summary:'Finds archived copies of source pages that are gone.',level:'revoked',levelDetail:'0.4.1',state:'revoked',stateLabel:'0.4.1 revoked, switched off',action:'Open'}),
h(A.ExtensionCard,{name:'Dead links',publisher:'oddments',icon:'external',summary:'Checks that recorded source links still answer.',level:'signed',levelDetail:'M4TB 9PLV',state:'below',stateLabel:'Below your least level',action:'Install',actionState:{disabled:true,reason:'This computer installs only Reviewed extensions'}}),
h(A.ExtensionCard,{name:'Palette lab',publisher:'mapmaker',icon:'palette',summary:'Builds a study palette from the pictures you pick.',level:'verified',levelDetail:'mapmaker',state:'needs',stateLabel:'Needs smidja explorer 1.6',muted:true})),
h('div',{style:{display:'flex',flexDirection:'column',gap:4,width:'100%'}},h(A.ExtensionCard,{layout:'row',name:'Tag translator',publisher:'Kana Works',icon:'book',summary:'Turns Japanese, Chinese and Korean raw tags into your tag names.',level:'reviewed',levelDetail:'1.2.0',action:'Install'}),h(A.ExtensionCard,{layout:'row',name:'Source lookup',publisher:'smidja',icon:'search',summary:'Looks pictures up on SauceNAO and suggests their post and artist.',level:'reviewed',levelDetail:'0.2.0',state:'update',stateLabel:'0.2.0 to review',action:'Update'})));})()""",
    "An extension as the marketplace lists it, in Discover: its mark, name, publisher and source, a line of what it does, the level of the version it would install, and how it stands here.",
    ["The one way an extension of the marketplace is shown in a list: Discover's grid (`card`), Discover narrow and a search's results (`row`). Installed extensions stay rows of the Table on Installed (board 189); updates stay rows of a Table (board 210).",
     "Built with the Extensions redesign (direction A, boards 223 to 227, chosen and built 2026-12-11): `size` `lg` for Discover's gallery, with `asks`, what the extension asks for at a glance; `layout` `list` for Installed, an extension per row with its switch and a `version` after the publisher, replacing the Table of board 189; states `off` and `failed`.",
     "Card: a `raised` box, `radius-md`, `space-3` inside: the ExtensionIcon at 48 and the name (600) over the publisher and the source in `mute`; the line, two lines at most; at the foot the TrustMark, the state as a Status, and one quiet button. Row: the same in one line, the icon at 32, the line one line in `mute`.",
     "The name is the card's one press: its button's area covers the card, so a click anywhere opens the extension's page, and the focus ring is the card's (`ring`). The action is a second Tab stop above it. Tab order: name, action, then the next card. One primary button per view holds: the card's button is always quiet; it opens the review, never installs by itself.",
     "The level is the version's it would install, never a mark of the extension as a whole; the state wins over nothing: a card shows at most one Status, in the order revoked, below, needs, update, installed.",
     "No install counts, ratings, prices or ranks: a card says who made it, what was checked, and where it is listed. Its picture is the index's checked icon; a card never shows a screenshot.",
     "The words are the screen's: the app's i18n gives `stateLabel`, `action` and the reasons; Go sends the item's title, publisher, source, level and state as codes and data."])

add("SettingRow", "Inputs", 300, [
    ("title", "string", "What the setting is, in 500: `Extensions on`. With `controlId` it is the control's `<label>`, so a click on it presses the switch."),
    ("hint", "string", "What it does, one or two short sentences under the title in `mute`, never inline after it: `Off stops them all: their parts, commands and background lines go until you switch them on.`"),
    ("control", "ReactNode", "The control, at the row's right end: a Switch (with `aria-label` the title), a SegmentedControl, a MenuButton, a Slider, a small Button. One control; a setting with two is two rows."),
    ("controlId", "string", "The control's id: the title becomes its label and the hint its description (`aria-describedby` `<id>-hint`)."),
    ("children", "ReactNode", "What belongs to the setting under its hint: a Status, an InlineError, a path in mono, a short list. Not another setting."),
    ("variant", "'raised' | 'plain'", "`raised` (default): its own `raised` ground, `radius-md`, `space-2` `space-3` inside, a setting on a section's panel. `plain`: no ground, `space-2` above and below, a setting inside a Card or a panel that already has one (an extension's page, board 191)."),
    ("disabled", "boolean", "The title in `mute`; give the control its own `disabled` and reason."),
], """(function(){var sw=function(on,l){return h(A.Switch,{defaultChecked:on,'aria-label':l});};
return col(h('div',{style:{width:'100%',display:'flex',flexDirection:'column',gap:8}},
h(A.SettingRow,{title:'Extensions on',hint:'Off stops them all: their parts, commands and background lines go until you switch them on.',control:sw(true,'Extensions on')}),
h(A.SettingRow,{title:'Run in the background',hint:'Lets Dead links check your sources while the app is open, within the limits below.',control:sw(false,'Run in the background')},h(A.Status,{tone:'warn'},'Waits for your review of 0.4.1')),
h(A.SettingRow,{title:'Thumbnail size on disk',hint:'Bigger thumbnails look sharper in the grid and take more space.',control:h(A.MenuButton,{value:'256 px',items:[{label:'192 px',value:'192'},{label:'256 px',value:'256',checked:true}]})})),
h('div',{style:{width:420,padding:12,borderRadius:8,boxShadow:'inset 0 0 0 1px var(--line)'}},h(A.SettingRow,{variant:'plain',title:'Use the graphics card for background work',hint:'Off keeps the card free for games and video; tagging waits until you switch it on.',control:sw(true,'Use the graphics card for background work')}),h(A.SettingRow,{variant:'plain',disabled:true,title:'Keep a file log',hint:'Needs the library on a drive the app can write to.',control:h(A.Switch,{disabled:true,'aria-label':'Keep a file log'})})));})()""",
    "One setting: its title with what it does under it, and its one control at the row's right end; the words take the width the row has.",
    ["A row: the text column (`flex: 1 1 column-md`) and the control (`flex: none`, pushed to the right end). The title in 500; the hint under it in `mute`, 12/16, never inline after the title, held to `measure-text` so a long hint stays readable on a wide window.",
     "The text column grows with the row: on a section's panel the words take the width the row has, never a fixed label column beside the control (board 215 replaced board 98's label column). Below `column-md` plus the control, the control wraps under the words, still at the right.",
     "`raised` is a setting on a section's panel, one raised ground per setting, `space-3` between rows (the section places them, as it places its headings and status lines). `plain` is a setting inside a Card or a panel that already has a ground: rows `space-2` apart, no rule between them.",
     "The control is one of the system's: Switch for what applies at once (its `aria-label` the title), SegmentedControl for a choice of two to four shown side by side (Thumbnail size, When you close the window), MenuButton for a choice of more, Slider for an amount, a small quiet Button for an action. A Checkbox is not a setting that applies at once: it belongs in a Dialog's form.",
     "Under the hint, `children` holds what belongs to this setting only: a Status (Waits for your review), an InlineError, a path in mono. A second control is a second SettingRow.",
     "The one way a setting is drawn, in Settings and on an extension's page: replaces the hand-made `settings__row` with `settings__label` and an inline `hint` (Extensions on, an extension's background and scope, the file log, thumbnails, background GPU work) and a Switch's own `label` with a sibling hint (the viewer, privacy).",
     "Disabled: the title in `mute`, the control disabled with its reason; the hint stays readable and says what it needs."])

add("Sparkline", "Content", 110, [
    ("values", "number[]", "The figures, oldest first, at even steps (a snapshot every five minutes over the day). An empty list draws a dashed line: nothing measured yet."),
    ("kind", "'line' | 'bars'", "`line` (default) for a level over time (the heap, the goroutines); `bars` for a count per step (queries in five minutes)."),
    ("width", "number", "In px. Default 96."),
    ("height", "number", "In px. Default 20, one line of a Table."),
    ("min", "number", "The foot of the scale. Default the least value; give 0 for counts so a flat line is not drawn as a climb."),
    ("max", "number", "The top of the scale. Default the greatest value."),
    ("limit", "number", "A dashed line at a figure that matters (the slow-query threshold, a heap the app warns over)."),
    ("tone", "'warn' | 'danger'", "The line in `warn` or `danger`, when the figure it follows is past its limit; the figure beside it says so in words too."),
    ("title", "string", "Tooltip: the range in words, `182 to 240 MB since 09:10`."),
    ("aria-label", "string", "What it follows and its range in words, read in place of the line."),
], """col(row(h(A.Sparkline,{values:[182,190,188,201,214,209,222,236,231,240],'aria-label':'Heap over the day, 182 to 240 MB'}),h('span',{className:'ap-mono'},'240 MB')),
row(h(A.Sparkline,{kind:'bars',min:0,values:[3,8,2,14,30,12,6,4,9,22,5,3],'aria-label':'Queries a step'}),h('span',{className:'ap-mono'},'1,204')),
row(h(A.Sparkline,{tone:'warn',limit:250,values:[120,140,160,210,260,300,280],'aria-label':'Slowest query, past 250 ms'}),h('span',{className:'ap-mono'},'280 ms')),
row(h(A.Sparkline,{values:[],'aria-label':'Not measured yet'}),h('span',{style:{color:'var(--mute)'}},'Not measured yet')))""",
    "A small line of figures over time with no axes, beside the figure it follows.",
    ["One ink (`text`), 1.5px, the last value a dot; no axes, ticks, grid or legend: the figure beside it and its tooltip carry the numbers. A Chart is for a figure read on its own; a Sparkline is a figure's shape inside a row.",
     "It sits in a Table cell or beside a Facts value, 96 by 20 by default, so a row keeps its height.",
     "`tone` only when the figure is past its `limit`, and the row says so in words as well; colour never carries it alone.",
     "Its `aria-label` says what it follows and the range in words; the screen writes it from the catalogue.",
     "Drawn once from the values given: it never animates or polls. The screen hands it the snapshots it read (board 218)."])

add("LayoutMap", "Content", 150, [
    ("cells", "number[]", "One value from 0 to 1 per cell, row by row: how much edge the cell holds, 1 the most. Go sends them (16 by 16 from the 32 by 32 greys the perceptual hash reads)."),
    ("side", "number", "Cells across and down. Default the square root of the count."),
    ("size", "number", "The map's side in px. Default 96."),
    ("marked", "number[]", "The cells, by index, two pictures differ in most: outlined in `warn`, at most a handful."),
    ("caption", "string", "Under the map in `mute`: the file's name or what it is (`The sketch`)."),
    ("aria-label", "string", "What it shows, in words: `The layout of sketch_04.png`."),
], """(function(){var a=[],b=[];for(var i=0;i<256;i++){var x=i%16,y=Math.floor(i/16);var e=(Math.abs(x-7.5)<1.2||Math.abs(y-9)<1)?0.85:(x>3&&x<12&&y>3&&y<14?0.3:0.05);a.push(e);b.push(Math.min(1,e*(0.8+((i*37)%7)/20)));}
return row(h(A.LayoutMap,{cells:a,caption:'The sketch','aria-label':'The layout of the sketch'}),h(A.LayoutMap,{cells:b,marked:[22,23,200],caption:'Its render','aria-label':'The layout of the render'}));})()""",
    "A picture's layout at a low resolution with its colour left out: where its edges are, darker for more.",
    ["A square grid of cells, each a mix of `text` into `panel` by its value, 1px `line` between them, `radius-sm`; never a colour of the picture, since colour is what it leaves out.",
     "Shown in pairs, the file asked about and the one found, beside their thumbnails, so the owner sees why a sketch is found by its render (board 221).",
     "`marked` outlines in `warn` the few cells the two differ in most; a reason in words goes beside it, never the outline alone.",
     "Go sends the cells as numbers; the map draws nothing it is not given and works the same on any picture."])

# Toggle is replaced by Switch and Checkbox
shutil.rmtree(os.path.join(comp, "Toggle"), ignore_errors=True)

PAGE = """<!-- @dsCard group="%(group)s" height=%(height)d -->
<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Geist:wght@400;500;600&family=Geist+Mono:wght@400;500&display=swap">
<style>
html,body{margin:0}
body{box-sizing:border-box;padding:16px;background:var(--panel);color:var(--text);font:13px/20px Geist,system-ui,"Segoe UI",sans-serif}
</style>
</head>
<body>
<div id="root"></div>
<script>
(function () {
var A = window.AtelierPaper, h = React.createElement;
function box(dir, gap, kids) { return h.apply(null, ['div', { style: { display: 'flex', flexDirection: dir, flexWrap: dir === 'row' ? 'wrap' : 'nowrap', alignItems: dir === 'row' ? 'center' : 'flex-start', gap: gap } }].concat(kids)); }
function row() { return box('row', 8, [].slice.call(arguments)); }
function col() { return box('column', 12, [].slice.call(arguments)); }
ReactDOM.createRoot(document.getElementById('root')).render(%(js)s);
})();
</script>
</body>
</html>
"""

add("Lightbox", "Feedback", 420, [
    ("src", "string", "The picture, from the app's own route."),
    ("alt", "string", "What the picture shows: the image's name for a screen reader, and the title when none is given."),
    ("width", "number", "The picture's own width in pixels: its size at 100%."),
    ("height", "number", "The picture's own height in pixels."),
    ("title", "string", "In the head, in `label` weight: the place's heading. Default `alt`."),
    ("caption", "string", "Under the picture in `mute`."),
    ("actual", "boolean", "At its own size (100%) rather than fitted. Leave out to let it keep its own state; it opens fitted."),
    ("onActual", "(actual: boolean) => void", ""),
    ("fitLabel", "string", "The first segment. Default `Fit`, as the viewer's."),
    ("actualLabel", "string", "The second segment. Default `100%`, as the viewer's."),
    ("sizeLabel", "string", "Names the segments, as the viewer's: `Size of the picture`."),
    ("closeLabel", "string", "Names the close button and is its tooltip. Default `Close`."),
    ("onClose", "() => void", "Close, Escape, or a press on the ground around it. The parent takes it away and the focus goes back to what opened it."),
    ("tone", "string", "For a board without a picture: the stage's colour."),
], """h('div',{style:{width:640}},h(A.Lightbox,{alt:'Similarity map of 240 files',title:'Similarity map',width:1600,height:900,tone:'linear-gradient(135deg,#d9cbb4,#8c7767)',caption:'240 files by look; each cluster opens its files',sizeLabel:'Size of the picture'}))""",
    "A picture seen whole over the window, as the site's screenshots are: fitted, or at its own size and moved by dragging.",
    ["A modal over the window, as a Dialog: `panel`, `radius-lg`, `shadow-dialog`, `space-4` padding, never wider or taller than the window less `space-6` each side. The focus goes to the picture and back to what opened it.",
     "Head: the title in `label` weight, a SegmentedControl Fit and 100% (the viewer's words and keys), and a plain icon Button `close`. Under the head the stage on `raised`, `radius-md`; the caption under it in `mute`.",
     "Fit shows the whole picture, never past its own size; 100% shows its pixels, the stage scrolling, and a drag moves it (the grab pointer). A press on the picture turns between the two; F is Fit, 1 is 100%, the arrows scroll the stage, which takes the focus (`ring-inset`).",
     "Escape, Close or a press on the ground outside puts it away. It holds the picture alone: hotspots stay on the place's ImageMap. Nothing in it moves on its own.",
     "Opened from an ImageMap's zoom button (an image block's `zoom`); the one way the app shows an extension's picture larger."])


dts = ["// Atelier Paper components: window.AtelierPaper", "import type { ReactNode } from 'react';", "",
       "export type IconName = " + " | ".join("'%s'" % n for n in ICON_NAMES) + ";", "",
       "/** The one shape of an action handed to a component (Toast, JobCard). */",
       "export interface UiAction {", "  label: string;", "  onClick: () => void;",
       "  /** As Button. Default quiet. */", "  variant?: 'primary' | 'quiet' | 'plain' | 'danger';", "  icon?: IconName;", "  /** As Button: makes it a toggle, with aria-pressed. */", "  pressed?: boolean;", "  /** Tooltip; with keys, the label and the keys, as \"Undo (Ctrl Z)\". */", "  title?: string;", "  /** The key that does the same, one text per key (['Ctrl', 'Z']): a Toast draws them after the label as key faces (board 184). */", "  keys?: readonly string[];", "}", ""]
for name, c in P.items():
    d = os.path.join(comp, name)
    os.makedirs(d, exist_ok=True)
    open(os.path.join(d, "preview.html"), "w", encoding="utf-8", newline="\n").write(PAGE % dict(group=c["group"], height=c["height"], js=c["js"]))
    rp = os.path.join(d, "README.md")
    if c["summary"]:
        md = c["summary"] + "\n\n" + "\n".join("- " + r for r in c["rules"]) + "\n"
    else:
        md = open(rp, encoding="utf-8").read().split("\n## Props")[0].rstrip() + "\n"
    md += "\n## Props\n\n| Prop | Type | Notes |\n|---|---|---|\n"
    for n, t, note in c["props"]:
        md += "| `%s` | `%s` | %s |\n" % (n, t.replace("|", "\\|"), note)
    md += "\nMount it as `AtelierPaper.%s`.\n" % name
    open(rp, "w", encoding="utf-8", newline="\n").write(align(md))
    dts.append("export interface %sProps {" % name)
    for n, t, note in c["props"]:
        key = "'%s'" % n if "-" in n else n
        if note:
            dts.append("  /** %s */" % note.replace("`", ""))
        dts.append("  %s?: %s;" % (key, t))
    dts.append("}")
    dts.append("export declare function %s(props: %sProps): JSX.Element;" % (name, name))
    dts.append("")
open(os.path.join(comp, "index.d.ts"), "w", encoding="utf-8", newline="\n").write("\n".join(dts))

# README: components section
p = os.path.join(root, "project", "README.md")
s = open(p, encoding="utf-8").read()
a = s.index("## Components"); b = s.index("## Icons")
new = """## Components

Eighty-eight coded components, each with a live example, its rules and its props on the Components page. They are React 18 components in one script, on the global `window.AtelierPaper`.

| Group | Components |
|---|---|
| Actions | Button, SegmentedControl, Switch, Checkbox, DownloadButton, PlayButton, PlayerBar |
| Inputs | Field, Picker, Chooser, IconPicker, Slider, Chip, PermissionList, SettingRow |
| Navigation | TitleBar, Tabs, Breadcrumbs, SidebarRow, Menu, MenuButton, PageNav, SiteHeader, SiteFooter |
| Content | GridTile, Strip, FolderTile, ListRow, Table, Marked, Heading, PropertyList, RelationList, LicenceBlock, Disclosure, Snippet, Prose, Card, Facts, ReorderList, KeyHints, Badge, MediumBadge, SourceChip, Swatch, PaletteStrip, Palette, Status, StatusBar, Progress, Icon, FaceBox, FaceCutout, Article, Callout, Figure, Wordmark, FeatureBlock, Reveal, TileWall, Showcase, FeatureTiles, ScrollStory (retired), TryDemo, BlockFrame, ImageMap, Chart, Sparkline, LayoutMap, CanvasFrame, TrustMark, ExtensionIcon, ExtensionCard |
| Feedback | SelectionBar, Banner, InlineError, Toast, ToastHost, Popover, Dialog, Lightbox, EmptyState, TabState, LoadFailed, DropTarget, DragHint, DownloadRow, JobCard |

To use them, load `components/bundle.css`, then `components/bundle.js`, after React and ReactDOM 18. On a Design canvas, copy those two files and `tokens.json`; no provider is needed. The stylesheet reads the colour, radius and size tokens as CSS variables and falls back to the Paper values where a variable is not set, so it also works without `tokens.css`. Set the font (Geist, 13px) and text colour on the container: the components inherit both.

Rules that hold across all of them:

- Use the component wherever one exists; build only layout and screens in your own markup.
- One primary button per view. Everything else is quiet.
- Text the interface writes is in sentence case: a capital first letter, the rest lower. That covers headings, section labels, column headers, buttons and tool tabs. No all-capitals labels. Names the user owns (folders, files, tags, programs, model ids) are shown exactly as they are.
- The current item, wherever it is (sidebar, list, menu), is a `chip` fill; a 3px `accent` bar marks the one you are in.
- Filled chips were confirmed by a person; dashed outlined chips were proposed by a model.
- Shadows appear only on things that float: menus, dialogs and toasts, each from its elevation token (`shadow-float`, `shadow-dialog`, `shadow-toast`).
- Keyboard focus is a 2px `panel` gap and a 2px `accent` ring, the `ring` token. A screen's own focus target takes the class `ap-ring` (the ring on `:focus-visible`, or with `is-focus` on a board); in a box that scrolls, where the ring outside would be cut, `ap-ring-inset` (`ring-inset`, inside the edge). A grid or list of items that holds the focus itself (the file grid, find similar, the palette and look-alike results) never rings its own box: the item under the cursor takes `ring-inset` inside its cell while the grid has the focus, with Shift held or not. A view never draws its own outline.
- What lies over what is a layer token: `layer-raised`, `layer-edit`, `layer-drop`, `layer-screen`, `layer-fullscreen`, `layer-float`, `layer-toast`, `layer-drag`. A view never types a z-index.
- Motion is a token, and rare in the app: `motion-quick` (120 ms, ease-out) fades a picture in once it has loaded (GridTile), and nothing else moves on its own; with reduced motion it is 0. An animated file plays on its tile only while the owner points at it or the cursor is on it, one tile at a time (GridTile `animation`, `playing`), and never with reduced motion: the screen leaves `animation` out. A read shows that it waits only past `wait-slow` (150 ms): before, nothing; after, the old content stays until the new replaces it, or a first read draws its rows' places (Table `loading`). Never an empty state before the first answer (board 110).
- The site moves more, and only through its five components (boards 185 to 188 and 240): Reveal (a part rises and fades in once, `motion-reveal`, `motion-stagger` along a row), TileWall (the library's pictures drifting, `motion-drift`, for 30 s), Showcase (the screens crossfading, `motion-crossfade`, moving on every `motion-turn`, once round), FeatureTiles (the features, each tile playing a scene of the page's own once) and TryDemo (a search typed by itself, `motion-type` a letter, each sample once). The pictures move, the chrome does not; nothing follows the scroll; whatever moves on its own ends by itself, and before that waits under the pointer or the focus or has a PlayButton, and stays where the visitor chose; with reduced motion each draws its end, and without script every part is simply there.
- A drop is one look, DropTarget: the dashed outline in `text`; what it does is said by the pointer, DragHint.
- An action handed to a component is a UiAction, `{label, onClick, variant?, icon?, pressed?, title?, keys?}` (Toast, JobCard); a component with one button takes `action` and `onAction`. `onMenu` is a menu button's press (Chip's chevron); `onContextMenu` is a right click or the menu key (Table, ListRow, SidebarRow, Chip).
- One pattern, one component: one TitleBar for the window's top, one Heading (four levels, one fold), one Status, one StatusBar for the window's last line, one MenuButton to open a menu, one Table for rows with columns, one ToastHost, one TabState and one LoadFailed for a tab's states, one DropTarget and one DragHint, one Swatch for a colour and one Palette for a picture's palette (its strip is PaletteStrip), one InlineError for a form's or a dialog's failure, one KeyHints for the keys a screen answers to, one ReorderList for a list the owner puts in order, one Card for a raised box of one thing, one Facts for facts side by side, one Article for a long text to read (the guide, the site's pages), one Callout for a note beside it, one Figure for a picture of the app, one Lightbox for a picture seen whole over the window, one Wordmark wherever the product names itself, one DownloadButton, one FaceBox for a mark on a picture, one BlockFrame around an extension's view, one CanvasFrame around its own component, one TrustMark for who made it, one ExtensionIcon for its mark, one ExtensionCard for an extension the marketplace lists, one Chooser for a library folder or file, one SettingRow for a setting, one Sparkline for a figure's shape over time, one LayoutMap for a picture's layout. A view never draws its own copy.
- Values are tokens: a screen's stylesheet places components (flex, grid, its columns from the `column-*` and `measure` tokens) and never restyles them; a look a screen needs is a prop or a variant here first (board 101).

"""
s = s[:a] + new + s[b:]
s = s.replace("Inline stroke icons, 16px, 1.5px stroke, in the text colour.", "Use the `Icon` component: stroke icons, 16px, 1.5px stroke, in the text colour.")
open(p, "w", encoding="utf-8", newline="\n").write(align(s))
print(len(P), "components;", len(css), "bytes css")
