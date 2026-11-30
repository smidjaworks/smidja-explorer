import os, re, sys, shutil

root = sys.argv[1]
comp = os.path.join(root, "project", "components")

T = {
    "bg": "var(--bg, #e7e7e7)", "panel": "var(--panel, #ffffff)", "raised": "var(--raised, #f2f2f2)",
    "chip": "var(--chip, #e6e6e6)", "line": "var(--line, #c4c4c4)", "text": "var(--text, #151515)",
    "mute": "var(--mute, #5a5a5a)", "accent": "var(--accent, #151515)", "on": "var(--on-accent, var(--on, #ffffff))",
    "warn": "var(--warn, #8a5a00)", "ok": "var(--ok, #1f7a45)", "danger": "var(--danger, #b3261e)",
    "rsm": "var(--radius-sm, 6px)", "rmd": "var(--radius-md, 8px)", "rlg": "var(--radius-lg, 10px)",
    "pill": "var(--radius-pill, 999px)", "ctlsm": "var(--control-sm, 28px)", "ctl": "var(--control, 32px)",
    "rowh": "var(--row, 32px)", "mono": 'var(--font-mono, "Geist Mono", ui-monospace, Consolas, monospace)',
    "cool": "var(--thumb-cool, #6b7f93)", "warm": "var(--thumb-warm, #8c7767)",
    "mark": "var(--mark, #d4d4d4)",
}

CSS = r"""/* Atelier Paper components. Every value comes from a token, with the Paper value as fallback. */
.ap-icon{flex:none;display:block}
.ap-mono{font-family:$mono;font-size:12px}
.ap-focus,.ap-btn:focus-visible,.ap-seg button:focus-visible,.ap-switch:focus-visible,.ap-check:focus-visible,.ap-row:focus-visible,.ap-picker:focus-visible,.ap-crumb:focus-visible,.ap-folder:focus-visible,.ap-pill__action:focus-visible,.ap-pill__open:focus-visible,.ap-tab__label:focus-visible,.ap-menu button:focus-visible,.ap-lrow__sort:focus-visible,.ap-disclosure__toggle:focus-visible,.ap-group--button:focus-visible,.ap-iconpick button:focus-visible,.ap-chip__press:focus-visible,.ap-chip__menu:focus-visible,.ap-rel__row:focus-visible{outline:0;box-shadow:0 0 0 2px $panel,0 0 0 4px $accent}

.ap-btn{display:inline-flex;align-items:center;justify-content:center;gap:6px;height:$ctl;padding:0 12px;border:0;border-radius:$rsm;background:$chip;color:$text;font:inherit;white-space:nowrap;cursor:pointer}
.ap-btn--primary{padding:0 14px;background:$accent;color:$on;font-weight:600}
.ap-btn--plain{background:transparent}
.ap-btn--plain:hover{background:$chip}
.ap-btn--danger{color:$danger;font-weight:600}
.ap-btn--sm{height:$ctlsm;padding:0 10px}
.ap-btn--icon{width:$ctl;padding:0}
.ap-btn--icon.ap-btn--sm{width:$ctlsm}
.ap-btn--xs{height:24px;padding:0 8px}
.ap-btn--icon.ap-btn--xs{width:24px}
.ap-btn--round{width:44px;height:44px;padding:0;border-radius:22px;background:$panel;box-shadow:0 0 0 1px $line}
.ap-btn.is-muted{color:$mute}
.ap-btn[aria-pressed=true]{background:$chip;color:$text;font-weight:600}
.ap-btn:disabled{background:$raised;color:$line;cursor:default}

.ap-seg{display:inline-flex;padding:2px;border-radius:$rmd;background:$raised}
.ap-seg button{height:$ctlsm;padding:0 12px;border:0;border-radius:$rsm;background:transparent;color:$mute;font:inherit;cursor:pointer}
.ap-seg--fill{display:flex}
.ap-seg--fill button{flex:1;padding:0 8px}
.ap-seg button[aria-pressed=true]{background:$chip;color:$text;font-weight:600}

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

.ap-picker{display:inline-flex;align-items:center;gap:8px;height:$ctl;padding:0 10px;border:0;border-radius:$rsm;background:$raised;color:$text;font:inherit;white-space:nowrap;cursor:pointer}
.ap-picker--fill{display:flex;width:100%;box-sizing:border-box}
.ap-picker--fill .ap-picker__value{flex:1;text-align:left}
.ap-picker--lg{height:40px;padding:0 12px;border-radius:$rmd}
.ap-picker__label{color:$mute}
.ap-picker .ap-icon{color:$mute}

.ap-field,.ap-field__main{display:flex;flex-direction:column;gap:4px}
.ap-field__label{color:$mute}
.ap-field__well{display:flex;align-items:center;gap:8px;height:$ctl;padding:0 10px;border-radius:$rsm;background:$raised;color:$mute}
.ap-field__well--search{border-radius:$rmd}
.ap-field__well--lg{height:40px;padding:0 12px}
.ap-field__well--multi{align-items:flex-start;height:auto;min-height:72px;padding:8px 10px}
.ap-field__well--multi .ap-field__input{min-height:56px;resize:none;line-height:20px}
.ap-field__well--panel{background:$panel}
.ap-field__well:focus-within,.ap-field__well.is-focus{box-shadow:inset 0 0 0 2px $accent}
.ap-field__well.is-error{box-shadow:inset 0 0 0 2px $danger}
.ap-field__input{flex:1;min-width:0;height:100%;padding:0;border:0;outline:0;background:transparent;color:$text;font:inherit}
.ap-field__input::placeholder{color:$mute}
.ap-field__error{color:$danger}
.ap-field__hint{color:$mute}

.ap-chip{display:inline-flex;align-items:center;gap:6px;height:24px;padding:0 8px;border-radius:$rsm;background:$chip;color:$text;box-sizing:border-box;white-space:nowrap}
.ap-chip--suggested{background:transparent;border:1px dashed $mute}
.ap-chip--filter{background:$accent;color:$on;font-weight:500}
.ap-chip--excluded{color:$mute;text-decoration:line-through}
.ap-chip.is-muted{color:$mute}
.ap-chip__conf{font-family:$mono;font-size:11px;color:$mute}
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
.ap-rel__name{flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ap-rel__detail{color:$mute;white-space:nowrap}
.ap-rel__count{font-family:$mono;font-size:12px;color:$mute}
.ap-rel__empty{padding:4px 8px;color:$mute}
.ap-rel>.ap-btn{align-self:flex-start}

.ap-badge{font-family:$mono;font-size:12px;color:$mute}
.ap-badge--alert{padding:1px 6px;border-radius:$pill;background:$accent;color:$on;font-size:11px}
.ap-badge--key{padding:1px 6px;border-radius:4px;background:$chip;color:$text;font-size:11px;font-weight:500}

.ap-status{display:inline-flex;align-items:center;gap:6px}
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
.ap-pill__action{height:22px;padding:0 10px;border:0;border-radius:11px;background:$chip;color:$text;font:inherit;font-weight:500;cursor:pointer}

.ap-crumbs{display:flex;align-items:center;gap:2px;height:$ctl;padding:0 4px;border-radius:$rmd;background:$raised;color:$mute;box-sizing:border-box;min-width:0;overflow:hidden}
.ap-crumb{height:24px;padding:0 8px;border:0;border-radius:$rsm;background:transparent;color:$mute;font:inherit;white-space:nowrap;cursor:pointer}
.ap-crumb:hover{background:$chip}
.ap-crumb.is-current{color:$text;font-weight:600}
.ap-crumbs__badge{margin-left:auto;margin-right:4px;padding:1px 8px;border-radius:$pill;background:$chip;color:$text;font-size:11px;font-weight:500;white-space:nowrap}

.ap-tabs{display:flex;flex-wrap:wrap;align-items:center;gap:4px}
.ap-tab{display:flex;align-items:center;justify-content:center;gap:6px;height:34px;padding:0 12px;border-radius:$rmd $rmd 0 0;color:$mute}
.ap-tab.is-active{padding-right:8px;background:$panel;color:$text;font-weight:500}
.ap-tab__label{height:100%;padding:0;border:0;border-radius:4px;background:transparent;color:inherit;font:inherit;cursor:pointer}
.ap-tab__x,.ap-tabs__new{display:inline-flex;align-items:center;justify-content:center;padding:0;border:0;border-radius:4px;background:transparent;color:$mute;cursor:pointer}
.ap-tab__x{width:18px;height:18px}
.ap-tabs__new{width:32px;height:32px;border-radius:$rsm}

.ap-row{display:flex;align-items:center;gap:8px;width:100%;height:$rowh;padding:0 10px;border:0;border-radius:$rsm;background:transparent;color:$text;font:inherit;text-align:left;cursor:pointer}
.ap-row:hover,.ap-row.is-hover{background:$raised}
.ap-row.is-current{background:$chip;box-shadow:inset 3px 0 0 $accent;font-weight:600}
.ap-row.is-muted{color:$mute}
.ap-row__note{color:$mute;font-weight:400;white-space:nowrap}
.ap-row__label{flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ap-row__count{font-family:$mono;font-size:12px;font-weight:400;color:$mute}
.ap-row--cool .ap-icon{color:$cool}
.ap-row--warm .ap-icon{color:$warm}
.ap-row.is-muted .ap-icon{color:$mute}

.ap-menu{display:inline-flex;flex-direction:column;min-width:240px;padding:4px;border-radius:$rmd;background:$panel;box-shadow:0 0 0 1px $line,0 8px 24px rgba(0,0,0,.14)}
.ap-menu button{display:flex;align-items:center;justify-content:space-between;gap:24px;height:30px;padding:0 10px;border:0;border-radius:$rsm;background:transparent;color:$text;font:inherit;text-align:left;cursor:pointer}
.ap-menu button:hover,.ap-menu button.is-active{background:$chip}
.ap-menu kbd{font-family:$mono;font-size:11px;font-weight:500;color:$mute}
.ap-menu button.is-danger,.ap-menu button.is-danger kbd{color:$danger}
.ap-menu button:disabled,.ap-menu button:disabled kbd{background:transparent;color:$mute;opacity:.55;cursor:default}
.ap-menu hr{width:auto;height:1px;margin:4px 6px;border:0;background:$line}
.ap-menu button>.ap-icon{color:$mute}
.ap-menu button[aria-expanded=true]{background:$chip}
.ap-menu__parent{position:relative;display:flex;flex-direction:column}
.ap-menu--sub{position:absolute;top:-4px;left:calc(100% + 4px);z-index:1}
.ap-menu--sub.is-flipped{left:auto;right:calc(100% + 4px)}

.ap-tile{display:flex;flex-direction:column;gap:6px;min-width:0}
.ap-tile__img{position:relative;display:flex;align-items:center;justify-content:center;border-radius:$rsm;background:$cool;color:$mute;overflow:hidden}
.ap-tile__img img{position:absolute;inset:0;width:100%;height:100%;object-fit:cover}
.ap-tile--hover .ap-tile__img,.ap-tile--default:hover .ap-tile__img{box-shadow:0 0 0 2px $line}
.ap-tile--selected .ap-tile__img{box-shadow:0 0 0 3px $accent}
.ap-tile--focus .ap-tile__img{box-shadow:0 0 0 2px $panel,0 0 0 4px $accent}
.ap-tile--loading .ap-tile__img{background:$raised}
.ap-tile--error .ap-tile__img{background:$raised;box-shadow:inset 0 0 0 1px $line}
.ap-tile--cut .ap-tile__img{opacity:.45}
.ap-tile__corner{position:absolute;right:6px;bottom:6px;display:flex;opacity:0}
.ap-tile--hover .ap-tile__corner,.ap-tile:hover .ap-tile__corner,.ap-tile:focus-within .ap-tile__corner,.ap-tile__corner.is-shown{opacity:1}
.ap-tile__corner .ap-btn,.ap-tile__corner .ap-btn[aria-pressed=true],.ap-tile__corner .ap-btn--plain:hover{background:$panel;color:$text;box-shadow:0 0 0 1px $line}
.ap-tile__corner .ap-btn:focus-visible{box-shadow:0 0 0 2px $panel,0 0 0 4px $accent}
.ap-tile__badge{position:absolute;left:6px;bottom:6px;padding:1px 6px;border-radius:4px;background:$panel;color:$text;font-family:$mono;font-size:11px}
.ap-tile__label{color:$mute;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}

.ap-mark{padding:0;border-radius:2px;background:$mark;color:$text}

.ap-tile--kind .ap-tile__img{background:$raised;color:$mute}
.ap-tile--kind .ap-tile__img{flex-direction:column;gap:6px}
.ap-tile__img img.ap-tile__icon{position:static;inset:auto;flex:none;width:clamp(16px, 40%, 96px);height:auto;aspect-ratio:1 / 1;object-fit:contain}
.ap-tile__name{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}

.ap-folder{display:flex;align-items:center;gap:10px;width:100%;height:56px;padding:0 12px;border:0;border-radius:$rmd;background:$raised;color:$mute;font:inherit;text-align:left;box-sizing:border-box;cursor:pointer}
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

.ap-banner{display:flex;flex-wrap:wrap;align-items:center;gap:10px;padding:10px 12px;border-radius:$rmd;background:$raised;color:$text}
.ap-banner__text{flex:1 1 180px}
.ap-banner--warn{box-shadow:inset 3px 0 0 $warn}
.ap-banner--danger{box-shadow:inset 3px 0 0 $danger}

.ap-selbar{display:flex;align-items:center;gap:12px;height:44px;padding:0 8px 0 14px;border-radius:$rlg;background:$accent;color:$on;box-sizing:border-box}
.ap-selbar__summary{font-weight:600;white-space:nowrap}
.ap-selbar .ap-mono{opacity:.75}
.ap-selbar__actions{display:flex;align-items:center;gap:6px;margin-left:auto}
.ap-selbar .ap-btn{height:$ctlsm;padding:0 10px;background:transparent;color:$on;box-shadow:inset 0 0 0 1px $on}
.ap-selbar .ap-btn--primary{background:$on;color:$accent;box-shadow:none}

.ap-toast{display:inline-flex;align-items:center;gap:12px;padding:10px 12px;border-radius:$rmd;background:$accent;color:$on;box-shadow:0 6px 20px rgba(0,0,0,.18)}
.ap-toast__action{height:24px;padding:0 8px;border:0;border-radius:$rsm;background:$on;color:$accent;font:inherit;font-weight:600;cursor:pointer}

.ap-dialog{display:flex;flex-direction:column;gap:12px;max-width:440px;padding:20px;border-radius:$rlg;background:$panel;color:$text;box-shadow:0 0 0 1px $line,0 16px 40px rgba(0,0,0,.18);box-sizing:border-box}
.ap-dialog__title{font-size:15px;line-height:22px;font-weight:600}
.ap-dialog__body{color:$mute}
.ap-dialog__actions{display:flex;justify-content:flex-end;gap:8px}

.ap-empty{display:flex;flex-direction:column;align-items:center;gap:8px;padding:24px;border-radius:$rmd;background:$raised;color:$text;text-align:center}
.ap-empty--plain{background:transparent}
.ap-empty .ap-icon{color:$mute}
.ap-empty__title{font-size:15px;line-height:22px;font-weight:600}
.ap-empty__body{color:$mute}

.ap-disclosure{display:flex;flex-direction:column;gap:12px;min-width:0}
.ap-disclosure__head{display:flex;align-items:center;gap:8px;min-width:0;min-height:$ctlsm}
.ap-disclosure__toggle{display:inline-flex;align-items:center;gap:6px;min-width:0;height:$ctlsm;margin-left:-6px;padding:0 8px 0 6px;border:0;border-radius:$rsm;background:transparent;color:$text;font:inherit;text-align:left;cursor:pointer}
.ap-disclosure__toggle:hover{background:$raised}
.ap-disclosure__toggle .ap-icon{color:$mute}
.ap-disclosure__title{font-size:15px;line-height:22px;font-weight:600;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ap-disclosure__end{display:flex;align-items:center;gap:8px;min-width:0;margin-left:auto}
.ap-disclosure__summary{min-width:0;color:$mute;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ap-disclosure__body{display:flex;flex-direction:column;gap:12px;min-width:0}

.ap-group{display:flex;align-items:center;gap:8px;width:100%;min-width:0;padding:10px 2px 4px;border:0;border-bottom:1px solid $line;border-radius:0;background:transparent;color:$text;font:inherit;text-align:left;box-sizing:border-box}
.ap-group__name{min-width:0;font-weight:600;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ap-group__note{margin-left:auto;color:$mute;white-space:nowrap}
.ap-group--sticky{position:sticky;top:0;z-index:1;background:$panel}
.ap-group--button{border-radius:$rsm $rsm 0 0;cursor:pointer}
.ap-group--button:hover{background:$raised}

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
.ap-download__detail{min-width:0;color:$mute;font-family:$mono;font-size:12px;line-height:16px}
.ap-download__actions{display:flex;flex-wrap:wrap;gap:8px;margin-left:auto}
.ap-download__body{color:$mute;overflow-wrap:anywhere}
.ap-download--failed .ap-download__body{color:$danger}

.ap-licence{display:flex;flex-direction:column;gap:4px;min-width:0;padding:10px 12px;border-radius:$rmd;background:$raised}
.ap-licence__line{display:flex;flex-wrap:wrap;align-items:center;gap:4px 12px;min-width:0}
.ap-licence__name{min-width:0;font-weight:600;overflow-wrap:anywhere}
.ap-licence__id{padding:0 6px;border-radius:$rsm;background:$chip;font-family:$mono;font-size:12px;line-height:20px;white-space:nowrap}
.ap-licence__summary{margin:0;color:$mute}
.ap-licence__source{color:$mute;font-family:$mono;font-size:12px;line-height:16px;overflow-wrap:anywhere}
.ap-licence__links{display:flex;flex-wrap:wrap;gap:4px;margin-left:-8px}
.ap-licence__text{max-height:200px;margin:4px 0 0;padding:10px 12px;overflow:auto;border-radius:$rsm;background:$panel;color:$text;font-family:$mono;font-size:12px;line-height:18px;white-space:pre-wrap;overflow-wrap:anywhere}
.ap-licence__text:focus-visible{outline:0;box-shadow:0 0 0 2px $panel,0 0 0 4px $accent}

.ap-iconpick{display:inline-flex;flex-direction:column;gap:10px;padding:10px;border-radius:$rmd;background:$panel;box-shadow:0 0 0 1px $line,0 8px 24px rgba(0,0,0,.14)}
.ap-iconpick__grid{display:grid;grid-template-columns:repeat(6, $ctl);gap:4px}
.ap-iconpick__grid button{display:flex;align-items:center;justify-content:center;width:$ctl;height:$ctl;padding:0;border:0;border-radius:$rsm;background:transparent;color:$text;cursor:pointer}
.ap-iconpick__grid button:hover{background:$raised}
.ap-iconpick__grid button[aria-pressed=true]{background:$chip;box-shadow:inset 0 0 0 2px $accent}
.ap-iconpick--cool .ap-iconpick__grid .ap-icon{color:$cool}
.ap-iconpick--warm .ap-iconpick__grid .ap-icon{color:$warm}
.ap-iconpick__tints{display:flex;align-items:center;gap:8px;padding-top:10px;border-top:1px solid $line}
.ap-iconpick__tints button{width:24px;height:24px;padding:0;border:0;border-radius:$rsm;cursor:pointer}
.ap-iconpick__tints button[aria-pressed=true]{box-shadow:0 0 0 2px $panel,0 0 0 4px $accent}
.ap-iconpick__tint--ink{background:$text}
.ap-iconpick__tint--cool{background:$cool}
.ap-iconpick__tint--warm{background:$warm}
"""
css = re.sub(r"\$([a-z]+)", lambda m: T[m.group(1)], CSS)
assert "$" not in css and "</style" not in css
open(os.path.join(comp, "bundle.css"), "w", encoding="utf-8", newline="\n").write(css)

ICON_NAMES = ['search', 'close', 'folder', 'check', 'chevron-down', 'chevron-right', 'chevron-left', 'arrow-left', 'arrow-right', 'arrow-up',
              'plus', 'pause', 'lock', 'tag', 'image', 'trash',
              'pin', 'star', 'heart', 'heart-filled', 'bookmark', 'images', 'palette', 'brush', 'pencil', 'user', 'users', 'camera', 'film',
              'book', 'flag', 'box', 'home', 'download', 'cloud', 'sparkle', 'eye', 'layers',
              'rotate-left', 'rotate-right', 'flip-horizontal', 'flip-vertical', 'zoom-in', 'zoom-out', 'full-screen', 'exit-full-screen', 'alert']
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
    ("disabled", "boolean", ""),
    ("title", "string", "Tooltip."),
    ("onClick", "() => void", ""),
    ("children", "ReactNode", "The label: say what happens."),
], """col(row(h(A.Button,{variant:'primary'},'Primary'),h(A.Button,null,'Quiet'),h(A.Button,{variant:'plain'},'Plain'),h(A.Button,{variant:'danger'},'Delete'),h(A.Button,{disabled:true},'Disabled')),
row(h(A.Button,{variant:'primary',size:'sm'},'Small primary'),h(A.Button,{size:'sm'},'Small quiet'),h(A.Button,{icon:'search',iconOnly:true,'aria-label':'Search'}),h(A.Button,{variant:'plain',icon:'close',iconOnly:true,'aria-label':'Close'}),h(A.Button,{icon:'folder'},'Add folder')),
row(h(A.Button,{variant:'plain',icon:'heart',pressed:false,title:'Add to favourites'},'Favourite'),h(A.Button,{variant:'plain',icon:'heart-filled',pressed:true,title:'Take it out of favourites'},'Favourite')))""")

add("SegmentedControl", "Actions", 70, [
    ("options", "string[] | {value, label}[]", "Two to four choices. A comma-separated string also works."),
    ("value", "string", "Chosen value. Leave out to let it keep its own state."),
    ("defaultValue", "string", "First option if left out."),
    ("onChange", "(value: string) => void", ""),
    ("fill", "boolean", "Stretch to the width of the container, segments equal."),
    ("aria-label", "string", "What is being chosen."),
], """h(A.SegmentedControl,{options:['Grid','List','Details'],'aria-label':'View'})""")

add("Switch", "Actions", 90, [
    ("checked", "boolean", "Leave out to let it keep its own state."),
    ("defaultChecked", "boolean", ""),
    ("label", "string", "Sits to the right; part of the click target."),
    ("aria-label", "string", "Names the switch when it has no label."),
    ("disabled", "boolean", ""),
    ("onChange", "(checked: boolean) => void", ""),
], """col(h(A.Switch,{defaultChecked:true,label:'Show hidden files'}),h(A.Switch,{label:'Pause background work on battery'}))""",
    "An on/off setting that takes effect at once.",
    ["34 by 20px. On is `accent` with an `on-accent` knob; off is `mute` with a `panel` knob.",
     "Use for settings that apply immediately. For a choice that applies when a button is pressed, use Checkbox."])

add("Checkbox", "Actions", 90, [
    ("checked", "boolean | 'mixed'", "`mixed` when it stands for several items and only some are ticked. Leave out to let it keep its own state."),
    ("defaultChecked", "boolean | 'mixed'", ""),
    ("label", "string", ""),
    ("aria-label", "string", "Names the box when it has no label."),
    ("disabled", "boolean", ""),
    ("onChange", "(checked: boolean) => void", "Called with the state a click asks for: a mixed box asks for `true`."),
], """col(h(A.Checkbox,{defaultChecked:true,label:'Keep tags from removed copies'}),h(A.Checkbox,{label:'Also search file names'}),h(A.Checkbox,{defaultChecked:'mixed',label:'All 38'}))""",
    "A choice that applies when a button is pressed, or one of several selected items.",
    ["16px box, 4px corners. Checked is `accent` with an `on-accent` tick; unchecked is a 1.5px `mute` outline.",
     "Mixed is `accent` with an `on-accent` dash, for a box that stands for several items when some are ticked and some not, such as \"All 38\". It says `aria-checked=\"mixed\"`.",
     "A click on a mixed box ticks it, and so all it stands for; the next click unticks them all. Space does the same.",
     "The label sits to the right and is part of the click target."])

add("Field", "Inputs", 250, [
    ("label", "string", "Shown above in `mute`. Without one, pass `aria-label`."),
    ("value", "string", "With `onChange` it is controlled; without, it is the starting text."),
    ("placeholder", "string", "An example, never the label."),
    ("error", "string", "The reason, shown under the field in `danger`."),
    ("hint", "string", "Shown under the field in `mute`; hidden while there is an error."),
    ("search", "boolean", "Search look: magnifier icon and `radius-md`."),
    ("keyHint", "string", "Key hint at the right edge, such as `Ctrl K`."),
    ("size", "'md' | 'lg'", "32 or 40px tall. `lg` is for the one main search of a screen."),
    ("multiline", "boolean", "A note field, several lines tall."),
    ("ground", "'panel'", "Use on a `raised` surface, so the well stays visible."),
    ("icon", "IconName", "Icon at the left edge."),
    ("spellcheck", "boolean", "Off for paths and other text that is not prose."),
    ("children", "ReactNode", "Chips shown inside the well before the text, for active filters."),
    ("onChange", "(value: string) => void", ""),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:12,maxWidth:420}},h(A.Field,{search:true,placeholder:'Search tags, names, or describe an image',keyHint:'Ctrl K'}),h(A.Field,{label:'Label',value:'Typed value'}),h(A.Field,{label:'Note',multiline:true,value:'',hint:'Kept with the file. Saved as you type.'}),h(A.Field,{label:'New name',value:'ref:final?.jpg',error:'A name cannot contain : or ?'}))""")

add("Chip", "Inputs", 150, [
    ("variant", "'tag' | 'suggested' | 'filter' | 'excluded'", "Default `tag` (confirmed by a person)."),
    ("confidence", "number", "0 to 100; shown on a suggested tag."),
    ("count", "string | number", "How many images carry the tag."),
    ("muted", "boolean", "For a suggestion below the review threshold."),
    ("onClick", "() => void", "Makes the name a press: a click, Enter or Space. The cross stays a control of its own for the pointer; the chip is one stop for Tab, and Backspace on the press does what the cross does, Delete does not."),
    ("pressLabel", "string", "Names the press when the name alone does not say what it does."),
    ("onRemove", "() => void", "Adds the remove button."),
    ("removeLabel", "string", "Names the remove button. Default `Remove tag`."),
    ("kind", "string", "The tag's kind in words, before the name in `mute`, where tags of several kinds are mixed: `artist`, `person`. Never a colour."),
    ("warning", "boolean", "A warning mark in `warn` before the name: something about the tag waits for the owner's answer."),
    ("warningLabel", "string", "What the mark means, in words; its tooltip and accessible name, such as `Named as an artist on 34 files`. Required with `warning`."),
    ("title", "string", "Tooltip of the chip: where the tag or name came from."),
    ("onMenu", "() => void", "Adds a menu button (a small chevron) after the name; the screen opens its Menu under it. On a pressable chip the menu is also Shift+F10 or the menu key on the press."),
    ("menuLabel", "string", "Names the menu button, such as `More for 申鶴`. Default `More`."),
    ("menuOpen", "boolean", "The menu is open: `aria-expanded` on the button."),
    ("children", "ReactNode", "The tag name."),
], """col(row(h(A.Chip,null,'portrait'),h(A.Chip,{onRemove:function(){}},'aemeath'),h(A.Chip,{variant:'filter'},'Filter on'),h(A.Chip,{variant:'excluded'},'Excluded')),row(h(A.Chip,{variant:'suggested',confidence:92},'long hair'),h(A.Chip,{variant:'suggested',confidence:41,muted:true},'outdoors')),row(h(A.Chip,{variant:'suggested',confidence:90,onClick:function(){},onRemove:function(){},removeLabel:'Reject hatsune miku'},'hatsune miku'),h(A.Chip,{variant:'suggested',confidence:50,muted:true,onClick:function(){},onRemove:function(){},removeLabel:'Reject twintails'},'twintails')),row(h(A.Chip,{kind:'artist'},'xyz'),h(A.Chip,{kind:'person',variant:'suggested',confidence:72},'mira cos'),h(A.Chip,{title:'Answered in Review',onMenu:function(){},menuLabel:'More for 申鶴'},'申鶴'),h(A.Chip,{warning:true,warningLabel:'Named as an artist on 34 files',title:'Made before 30 Nov 2026',onMenu:function(){},menuLabel:'More for xyz',onRemove:function(){},removeLabel:'Remove xyz'},'xyz')))""",
    None, None)
add("RelationList", "Content", 210, [
    ("title", "string", "The relation, as a label: `Drawn by`, `Cosplayed by`, `Appears with`."),
    ("items", "{name, count, detail?}[]", "The related tags, the most files first; `count` is the files they share, `detail` an optional word in `mute` such as a kind."),
    ("onOpen", "(index: number) => void", "A row is a button: it opens the files with both tags."),
    ("moreLabel", "string", "The last line when there are more than the rows shown, such as `and 14 more`."),
    ("onMore", "() => void", "Shows the rest."),
    ("empty", "string", "Shown when there are no rows, such as `No artist on its files yet`."),
], """h('div',{style:{display:'flex',gap:24,flexWrap:'wrap'}},h('div',{style:{width:260}},h(A.RelationList,{title:'Drawn by',items:[{name:'xyz',count:34},{name:'abc',count:12},{name:'def',count:9},{name:'mori_k',count:7},{name:'tsubasa',count:5}],moreLabel:'and 14 more'})),h('div',{style:{width:260}},h(A.RelationList,{title:'Cosplayed by',items:[{name:'mira cos',count:6,detail:'person'}]})),h('div',{style:{width:260}},h(A.RelationList,{title:'Appears with',items:[],empty:'No other character on its files yet'})))""",
    "What a tag goes with on the files, worked out from the confirmed tags: a relation's label, then a row per related tag with the files they share.",
    ["The label in the `label` type and `mute`, like a SectionLabel without a fold.",
     "A row is a 28px button: the name, an optional word in `mute`, and the count in mono `mute` at the right; `raised` on hover. It opens the files that have both tags.",
     "The most files first; the screen shows five and puts the rest behind the last line, a plain button such as `and 14 more`.",
     "Never an other name and never a stored link: the rows say what the files show, and change with them. A stored relation (a character's series) is shown with Chips, not here.",
     "With no rows, one line in `mute` says so.",
     "The words are the screen's: the list writes no text of its own."])


add("Tabs", "Navigation", 80, [
    ("items", "(string | {value, label})[]", "The tabs, left to right. A plain string is both value and label; give values when two tabs may share a title."),
    ("value", "string", "The value of the active tab. Leave out to let it keep its own state."),
    ("onChange", "(value: string) => void", ""),
    ("onClose", "(value: string) => void", "The close button on the active tab."),
    ("closeLabel", "string", "Names the close button. Default `Close tab`."),
    ("onNew", "() => void", "The plus button at the end."),
    ("newLabel", "string", "Names the plus button. Default `New tab`."),
    ("aria-label", "string", "What the tabs are."),
], """h('div',{style:{padding:'8px 8px 0',borderRadius:'8px 8px 0 0',background:'var(--bg)'}},h(A.Tabs,{items:['characters','environments','Review'],defaultValue:'environments'}))""")

add("SidebarRow", "Navigation", 170, [
    ("label", "string", ""),
    ("icon", "IconName", "Left of the label; dropped on nested rows."),
    ("count", "string | number", "Shown right in `count` type."),
    ("current", "boolean", "The place the user is in."),
    ("level", "number", "Depth in the folder tree: 0, 1, 2. Each level indents 16px."),
    ("alert", "boolean", "Show the count as something that needs attention."),
    ("note", "string", "Short word at the right, such as `offline`."),
    ("muted", "boolean", "For a place that cannot be opened now."),
    ("title", "string", "Tooltip, such as the full path."),
    ("tint", "'cool' | 'warm'", "Colour of the icon, for a pin the owner coloured: `thumb-cool` or `thumb-warm`. Default the text colour; a muted row stays `mute`."),
    ("onClick", "() => void", ""),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:2,maxWidth:300}},h(A.SidebarRow,{icon:'star',tint:'warm',label:'Poses to study'}),h(A.SidebarRow,{icon:'folder',label:'characters',count:'2,104'}),h(A.SidebarRow,{icon:'folder',label:'environments',count:'640',hovered:true}),h(A.SidebarRow,{icon:'image',label:'All images',count:'12,480',current:true}),h(A.SidebarRow,{label:'sketches',count:'88',level:1}),h(A.SidebarRow,{icon:'tag',label:'Review',count:'12',alert:true}))""")

add("Menu", "Navigation", 250, [
    ("items", "(string | {label, value?, hint?, danger?, disabled?, active?, items?, open?} | '-')[]", "`'-'` is a divider. Put destructive items last. An item with `items` opens a submenu of them; `open` draws its submenu open, for a still board."),
    ("onSelect", "(value: string) => void", "Gets the `value` of the item, or its label when it has none."),
    ("onClose", "() => void", "Called on Escape."),
    ("autoFocus", "boolean", "Move keyboard focus into the menu when it appears."),
    ("aria-label", "string", "What the menu is for."),
], """h(A.Menu,{items:[{label:'Open',hint:'Enter',active:true},{label:'Rename',hint:'F2'},{label:'Find similar',hint:'Ctrl M'},{label:'Add to a collection',open:true,items:[{label:'Coat project',hint:'64',active:true},{label:'Armor sheets',hint:'212'},'-','New collection…']},{label:'Paste',hint:'Ctrl V',disabled:true},'-',{label:'Move to the recycle bin',hint:'Del',danger:true}]})""")

add("GridTile", "Content", 800, [
    ("src", "string", "The thumbnail. Without one the tile is a flat placeholder."),
    ("alt", "string", ""),
    ("state", "'default' | 'hover' | 'selected' | 'focus' | 'loading' | 'error' | 'cut'", ""),
    ("ratio", "string", "CSS aspect ratio of the image. Default `3 / 4`."),
    ("badge", "string", "Format badge, bottom left: GIF, a video length, a page count."),
    ("label", "string | ReactNode", "Caption under the tile; off in the default grid. A Marked marks the words a search matched."),
    ("tone", "string", "Placeholder colour for mockups."),
    ("height", "number", "Fixed height in px, for justified rows; replaces `ratio`."),
    ("kind", "string", "For a file that is not an image: its type, shown in place of a picture."),
    ("icon", "string", "For a file that is not an image: the system's icon of its type, centred above the type."),
    ("onIconError", "() => void", "The icon did not load; the tile keeps the type alone."),
    ("name", "string", "File name under the tile, in `text` colour."),
    ("reason", "string", "For `error`: why. Default `No preview`."),
    ("title", "string", "Tooltip, such as the full name."),
    ("onDblClick", "() => void", "Opens the file."),
    ("onPictureError", "() => void", "The picture did not load."),
    ("children", "ReactNode", "Overlay inside the image box."),
    ("corner", "ReactNode", "One control in the bottom-right corner of the image box, such as the favourites heart: a small plain icon Button with `pressed`. Shown while the pointer is over the tile or the focus is in it; presses, clicks, double clicks and Enter or Space on it stay in it, so they neither select nor open the file."),
    ("cornerShown", "boolean", "Keep the corner control shown without the pointer, such as the filled heart of a favourite."),
], """h('div',{style:{display:'grid',gridTemplateColumns:'repeat(4,minmax(0,1fr))',gap:12,maxWidth:640}},h(A.GridTile,{tone:'var(--thumb-cool)',label:'Heart, hidden',corner:h(A.Button,{variant:'plain',size:'xs',icon:'heart',iconOnly:true,pressed:false,'aria-label':'Favourite'})}),h(A.GridTile,{state:'hover',tone:'var(--thumb-warm)',label:'Heart under the pointer',corner:h(A.Button,{variant:'plain',size:'xs',icon:'heart',iconOnly:true,pressed:false,'aria-label':'Favourite'})}),h(A.GridTile,{tone:'var(--thumb-cool)',label:'A favourite',cornerShown:true,corner:h(A.Button,{variant:'plain',size:'xs',icon:'heart-filled',iconOnly:true,pressed:true,'aria-label':'Favourite'})}),h(A.GridTile,{label:'Default'}),h(A.GridTile,{state:'hover',tone:'var(--thumb-warm)',label:'Under the pointer'}),h(A.GridTile,{state:'selected',label:'Selected'}),h(A.GridTile,{state:'focus',tone:'var(--thumb-warm)',label:'Keyboard focus'}),h(A.GridTile,{state:'loading',label:'Loading'}),h(A.GridTile,{state:'error',label:'Cannot be read'}),h(A.GridTile,{state:'cut',tone:'var(--thumb-warm)',label:'Cut, waiting for paste'}),h(A.GridTile,{badge:'GIF',label:'With a badge'}),h(A.GridTile,{kind:'PDF',ratio:'4 / 3',name:'brief.pdf'}))""")

add("ListRow", "Content", 170, [
    ("cells", "(string | {text, mono?, onClick?, sort?})[]", "First cell is the name; `text` is a string or a node, such as a Marked for the words a search matched; `mono` sets numbers in `count` type. In the header, `onClick` makes the cell a button that sorts the table, and `sort` (`ascending` or `descending`) marks the column the table is ordered by."),
    ("columns", "string", "CSS grid columns shared by every row of the table."),
    ("header", "boolean", "The header row."),
    ("selected", "boolean", ""),
    ("muted", "boolean", "For files the library does not manage."),
], """h('div',{style:{maxWidth:560}},h(A.ListRow,{header:true,cells:[{text:'Name, A to Z',sort:'ascending',onClick:function(){}},{text:'Size',onClick:function(){}},{text:'Changed',onClick:function(){}}]}),h(A.ListRow,{cells:['forest_path_02.png',{text:'3.1 MB',mono:true},'Today']}),h(A.ListRow,{selected:true,cells:['aemeath_fullbody_03.jpg',{text:'2.4 MB',mono:true},'Today']}),h(A.ListRow,{muted:true,cells:['notes.txt',{text:'2 KB',mono:true},'12 Oct 2026']}))""")

add("Marked", "Content", 130, [
    ("text", "string", "The line of text, shown as it is."),
    ("marks", "{start, end}[]", "The ranges to mark, as offsets into `text` (from `start` up to but not including `end`). Ranges that overlap or touch are joined; out of range they are cut to the text; empty ones are dropped."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:12,maxWidth:420}},h(A.Marked,{text:'Title: Golden armor at dusk',marks:[{start:7,end:13},{start:14,end:19}]}),h('div',{style:{width:180}},h(A.GridTile,{tone:'var(--thumb-warm)',ratio:'4 / 3',name:'dusk_knight.jpg',label:h(A.Marked,{text:'Title: Golden armor at dusk',marks:[{start:7,end:13},{start:14,end:19}]})})),h(A.ListRow,{columns:'minmax(0, 1.2fr) 80px minmax(0, 1.6fr)',cells:['plates_ref.webp','Note',{text:h(A.Marked,{text:'... the gold armor plates for ...',marks:[{start:13,end:18}]})}]}))""",
    "A line of text with the words a search matched marked: a tile's caption, a cell of the details view.",
    ["The marked words sit on a `mark` fill with 2px corners and take the `text` colour; the rest keeps the colour of where it sits.",
     "Pass it where a GridTile takes its `label` or a ListRow cell its `text`.",
     "It takes text and ranges, never markup: the text is shown as it is, so nothing in it can become HTML.",
     "Ranges are offsets into the text as the script counts them. Overlapping ranges are joined; ranges out of the text are cut to it; empty ones are dropped."])

add("Badge", "Content", 70, [
    ("variant", "'count' | 'alert' | 'key'", "Plain count, a count needing attention, or a key hint. Default `count`."),
    ("children", "ReactNode", "The number or key name."),
], """row(h(A.Badge,null,'12,480'),h(A.Badge,{variant:'alert'},'3'),h(A.Badge,{variant:'key'},'F2'),h(A.Badge,{variant:'key'},'Ctrl K'))""")

add("Status", "Content", 70, [
    ("tone", "'ok' | 'warn' | 'danger' | 'idle'", "Default `idle`."),
    ("children", "ReactNode", "The word. Required: colour never stands alone."),
], """row(h(A.Status,{tone:'ok'},'Up to date'),h(A.Status,{tone:'warn'},'Paused'),h(A.Status,{tone:'danger'},'Failed'),h(A.Status,null,'Waiting'))""",
    "A coloured dot and a word for the state of a job, a model or a drive.",
    ["An 8px dot in `ok`, `warn`, `danger` or `mute`, always followed by a word in `text` colour.",
     "One or two words: \"Up to date\", \"Paused\", \"Failed\", \"Waiting\"."])

add("Progress", "Content", 120, [
    ("value", "number", "How far, from 0 to `max`."),
    ("max", "number", "Default 100."),
    ("tone", "'accent' | 'warn'", "`warn` for a paused job."),
    ("label", "string", "What is being done, and how many of how many."),
    ("aria-label", "string", "Names the bar when it has no label."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:14,maxWidth:420}},h(A.Progress,{value:62,max:140,label:'Tagging 62 of 140 images'}),h(A.Progress,{value:70,tone:'warn',label:'Paused while you work'}))""")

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
     "One icon is filled: heart-filled, the heart of a pressed toggle (a picture in favourites). It is the heart's outline, filled in the same colour.",
     "Need an icon that is not here? Draw it on the same 16px grid with the same stroke; never use emoji or a filled set."])

add("Banner", "Feedback", 180, [
    ("tone", "'info' | 'warn' | 'danger'", "Default `info`."),
    ("action", "string", "Label of the one button."),
    ("title", "string", "Optional bold lead-in."),
    ("primary", "boolean", "Make the button primary, when it is the one thing to do."),
    ("onAction", "() => void", ""),
    ("children", "ReactNode", "What happened and what still works."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:8,maxWidth:520}},h(A.Banner,{action:'Add it'},'This folder is not in the library yet.'),h(A.Banner,{tone:'warn',action:'Look again'},'The drive D: is not connected. Thumbnails still show.'),h(A.Banner,{tone:'danger',action:'Show them'},'3 files could not be moved.'))""")

add("Toast", "Feedback", 90, [
    ("action", "string", "Optional. `Undo` where the app can undo it."),
    ("onAction", "() => void", ""),
    ("children", "ReactNode", "What just happened, in one line."),
], """h(A.Toast,{action:'Undo'},'4 files moved to the recycle bin')""")

add("Dialog", "Feedback", 190, [
    ("title", "string", "The question."),
    ("children", "ReactNode", "One line on what is kept or lost."),
    ("confirm", "string", "Label of the primary button, named after what it does."),
    ("cancel", "string | 'none'", "Default `Cancel`; `none` hides it."),
    ("onConfirm", "() => void", ""),
    ("onCancel", "() => void", ""),
    ("onClose", "() => void", "Called on Escape."),
], """h(A.Dialog,{title:'Move 128 files to the recycle bin?',confirm:'Move 128 files'},'Their tags and notes are kept for 30 days in case you restore them.')""")

add("EmptyState", "Feedback", 160, [
    ("title", "string", "What is the case."),
    ("children", "ReactNode", "What to do about it."),
    ("action", "string", "Label of the one button."),
    ("icon", "IconName", "Optional icon above the title."),
    ("plain", "boolean", "No fill, when it already sits on a panel."),
    ("onAction", "() => void", ""),
], """h(A.EmptyState,{title:'No images match these filters',action:'Clear filters'},'Remove a filter or search the whole library.')""")


add("Slider", "Inputs", 70, [
    ("label", "string", "Shown to the left in `mute`."),
    ("aria-label", "string", "Names the slider when it has no label."),
    ("value", "number", "With `onChange` it is controlled; without, it is the starting value."),
    ("min", "number", "Default 0."),
    ("max", "number", "Default 100."),
    ("step", "number", ""),
    ("onChange", "(value: number) => void", ""),
], """h(A.Slider,{label:'Size',value:55})""",
    "A small slider for a value you set by feel, such as thumbnail size.",
    ["96px wide, in `accent`. The label sits to the left in `mute`.",
     "Use only where the exact number does not matter. For a number that matters, use a Field."])

add("Picker", "Inputs", 120, [
    ("value", "string", "The current choice."),
    ("label", "string", "Shown before the value in `mute`, such as `Sort`."),
    ("fill", "boolean", "Stretch to the width of the container."),
    ("size", "'md' | 'lg'", "32 or 40px tall."),
    ("mono", "boolean", "Set the value in mono type, for paths."),
    ("onClick", "() => void", "Opens the Menu with the choices."),
], """col(row(h(A.Picker,{value:'Newest first'}),h(A.Picker,{label:'Sort',value:'Name, A to Z'})),h('div',{style:{width:320}},h(A.Picker,{fill:true,value:'WD tagger, large'})))""",
    "A button that shows the current choice and opens a Menu with the others.",
    ["A `raised` well, 32px tall, with a chevron at the right.",
     "It shows the choice in words. Use SegmentedControl when there are four choices or fewer and room to show them all."])

add("IconPicker", "Inputs", 250, [
    ("icons", "IconName[]", "The icons to choose from, six to a row."),
    ("value", "IconName", "The chosen icon."),
    ("onChange", "(name: IconName) => void", "Called with the icon pressed."),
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
], """h('div',{style:{display:'grid',gridTemplateColumns:'repeat(3,200px)',gap:8}},h(A.FolderTile,{name:'environments',count:'640 images'}),h(A.FolderTile,{name:'sketches',count:'88 images',selected:true}),h(A.FolderTile,{name:'Empty folder',count:'0 items'}))""",
    "A folder in the grid view.",
    ["56px tall, `raised`, with the name and what is inside. Folders come before files.",
     "Selected is a 2px `accent` ring, the same as an image tile.",
     "With `onClick` it is a button. Without, it is a plain element, like an image tile: in a grid that takes the clicks and the arrow keys itself, the tab key does not stop on every folder."])

add("StatusPill", "Feedback", 130, [
    ("tone", "'ok' | 'warn' | 'danger' | 'idle'", "Colour of the dot. Default `idle`."),
    ("icon", "IconName", "Replaces the dot, such as `pause` or `lock`."),
    ("action", "string", "Label of the one button inside the pill."),
    ("ground", "'raised'", "Use on a `panel` surface. Default is a `panel` pill for the `bg` strip."),
    ("onAction", "() => void", ""),
    ("onOpen", "() => void", "Makes the words a button, which opens the details."),
    ("children", "ReactNode", "What the background work is doing, in a few words."),
], """h('div',{style:{padding:12,borderRadius:8,background:'var(--bg)'}},row(h(A.StatusPill,{tone:'ok'},'Up to date'),h(A.StatusPill,{tone:'ok',action:'Pause',onOpen:function(){}},'Tagging 62 of 140'),h(A.StatusPill,{tone:'warn',icon:'pause',action:'Run now'},'Paused while you work'),h(A.StatusPill,{tone:'danger',action:'Show'},'3 files failed'),h(A.StatusPill,null,'Drive D: not connected')))""",
    "The one place that says what the background work is doing, at the right of the tab strip.",
    ["30px tall, fully rounded. A dot or an icon, a few words, and at most one button.",
     "One pill per window. It never blocks: details open in the Queue tool. With `onOpen`, its words are a button that opens it; they underline on hover."])

add("SelectionBar", "Feedback", 90, [
    ("summary", "string", "How many items are selected."),
    ("detail", "string", "Their total size, in mono type."),
    ("aria-label", "string", "Names the toolbar. Default `Selection`."),
    ("children", "ReactNode", "Buttons for what can be done with the selection."),
], """h('div',{style:{width:640}},h(A.SelectionBar,{summary:'3 selected',detail:'7.9 MB'},h(A.Button,{size:'sm'},'Add tags'),h(A.Button,{size:'sm'},'Move to'),h(A.Button,{size:'sm'},'Delete'),h(A.Button,{size:'sm',variant:'plain',icon:'close',iconOnly:true,'aria-label':'Clear selection'})))""",
    "A bar that appears at the bottom of the grid while items are selected.",
    ["`accent` fill with `on-accent` text. Buttons inside are outlined.",
     "It replaces nothing: the grid stays usable above it. Esc clears the selection and hides the bar."])

add("Disclosure", "Content", 200, [
    ("title", "string", "The name of the section, in the `title` type."),
    ("open", "boolean", "Leave out to let it keep its own state."),
    ("defaultOpen", "boolean", "Default closed."),
    ("onToggle", "(open: boolean) => void", "Called with the new state when the heading is pressed."),
    ("summary", "string", "One line shown at the right while it is closed, such as kind, size and dimensions."),
    ("action", "string", "Label of one small button at the right, such as `Copy all`."),
    ("onAction", "() => void", ""),
    ("children", "ReactNode", "The body, drawn only while it is open."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:12,maxWidth:420}},h(A.Disclosure,{title:'File',summary:'JPEG · 2.4 MB · 2480 × 3508'},'Hidden while closed.'),h(A.Disclosure,{title:'Metadata',defaultOpen:true,action:'Copy all'},h(A.PropertyList,{items:[{label:'Camera',value:'Canon EOS R6'},{label:'Lens',value:'RF 50mm F1.8 STM'}]})))""",
    "A section of a panel that folds: a heading that opens and closes it, and its body.",
    ["The heading is one button: a chevron (right when closed, down when open) and the title in the `title` type. It carries `aria-expanded`.",
     "At the right, a one-line `summary` in `mute` while closed, and at most one small button.",
     "The body is drawn only while open. The panel remembers which sections are open."])

add("GroupHeader", "Content", 150, [
    ("name", "string", "The name of the group, in the strong body weight."),
    ("count", "string | number", "How many items it holds, as a count Badge."),
    ("note", "string", "Short text at the right, in `mute`."),
    ("sticky", "boolean", "Stays at the top of the scrolling panel while its group is scrolled; `panel` ground."),
    ("title", "string", "Tooltip."),
    ("onClick", "() => void", "Makes the whole header a button, such as one that selects the group's items."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:8,maxWidth:520}},h(A.GroupHeader,{name:'Today',count:'38',note:'Selected by a click on the header',onClick:function(){}}),h(A.GroupHeader,{name:'October',count:'2,941'}))""",
    "The heading over a group of items in a grid or a list.",
    ["The name in the strong body weight, a count Badge, and the `line` divider under them. A note may sit at the right in `mute`.",
     "With `sticky` it stays at the top of the panel while its group is scrolled. With `onClick` the whole header is a button.",
     "The same header is a row between the rows of a list."])

add("PropertyList", "Content", 200, [
    ("items", "{label, value, mono?, clamp?}[]", "The rows. `mono` sets the value in mono type, for paths and raw text; `clamp` shows at most that many lines, then a button."),
    ("moreLabel", "string", "Label of the button under a clamped value. Default `Show all`."),
], """h('div',{style:{maxWidth:420}},h(A.PropertyList,{items:[{label:'Name',value:'aemeath_fullbody_03.jpg'},{label:'Folder',value:'D:\\\\Refs\\\\Characters',mono:true},{label:'Size',value:'2.4 MB'},{label:'parameters',mono:true,clamp:3,value:'full body, long coat, winter street, soft rim light, looking back, detailed fabric folds, muted palette, three-quarter view, overcast, film grain, shallow depth of field, 50mm, studio backdrop, reference sheet'}]}))""",
    "Labels and their values, one pair to a row: the facts of a file, the metadata it carries.",
    ["A `dl`. The label column is 96px wide, in `mute`; the value wraps anywhere and can be selected.",
     "A value in mono type is shown as written: paths, text read from a file.",
     "A long value can stop after a few lines, with a plain button under it that shows the rest."])

add("Heading", "Content", 170, [
    ("title", "string", "What the panel shows, in the `title` type: a group, a batch, a tag."),
    ("meta", "string", "A few words beside the title, in `mute`, such as the kind and the place."),
    ("count", "string | number", "How many, beside the title in `count` type, such as `37 files`."),
    ("children", "ReactNode", "One or two lines under the title, in `mute`: what it is, or what to do."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:16,maxWidth:560}},h(A.Heading,{title:'3 copies of the same picture'},'They look the same but the files differ: another size, format or compression.'),h(A.Heading,{title:'26 Nov 2026, 14:02 to 14:12',meta:'Pixiv · Refs\\\\Armor',count:'37 files'}),h(A.Heading,{title:'hatsune miku',meta:'Character · vocaloid'},'Suggested for 38 files, 80% to 94%.'))""",
    "The heading of what a panel shows: a group of duplicates, a batch, a tag to review.",
    ["The title in the `title` type. Beside it, on the same line, a few words in `mute` and a count in `count` type; they wrap under it when the panel is narrow.",
     "Under it, one or two lines in `mute` that say what it is or what to do.",
     "The title is a second-level heading. One per panel, at its top; the groups inside take a GroupHeader, the groups of a sidebar a SectionLabel.",
     "A long name wraps anywhere rather than widening the panel."])

add("SectionLabel", "Content", 110, [
    ("title", "string", "The name of the group, in the `label` type."),
    ("open", "boolean", "With it, or with `onToggle` or `defaultOpen`, the label has the button that folds the group. Leave out to let it keep its own state."),
    ("defaultOpen", "boolean", "Open at first, keeping its own state."),
    ("onToggle", "(open: boolean) => void", "Called with the new state when the button is pressed."),
    ("toggleLabel", "string", "Names the button: what a press does, such as `Hide sites`. Default `Hide` or `Show` and the title."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:4,width:248}},h(A.SectionLabel,{title:'Tags in the results'}),h(A.SidebarRow,{icon:'tag',label:'rim light',count:'214'}),h(A.SectionLabel,{title:'Sites',defaultOpen:true}),h(A.SidebarRow,{icon:'cloud',label:'Pixiv',count:'41,208'}),h(A.SectionLabel,{title:'Batches',defaultOpen:false}))""",
    "The label over a group of a sidebar or a panel; with a fold, the button that hides and shows the group.",
    ["The title in the `label` type and `mute`. It is a second-level heading.",
     "With a fold, the smallest plain icon button comes before the title: a chevron down while the group is open, right while it is folded. It carries `aria-expanded` and is named by what a press does.",
     "The label folds nothing itself: the screen draws the group's rows only while it is open, and keeps the fold.",
     "Use GroupHeader for the heading of a group of items in a grid or a list, and Disclosure for a section of a panel in the `title` type."])

add("DownloadRow", "Feedback", 300, [
    ("name", "string", "What is downloaded: a model, the GPU pack, a part of it."),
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
    ("children", "ReactNode", "A line under it: what failed, what happens next."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:8,maxWidth:620}},h(A.DownloadRow,{name:'PixAI tagger v0.9',detail:'1.27 GB',state:'downloading',status:'Downloading',value:41,progress:'520 MB of 1.27 GB · about 1 min left',pauseLabel:'Pause'}),h(A.DownloadRow,{name:'JoyTag',detail:'366 MB',state:'paused',status:'Paused',value:63,progress:'231 MB of 366 MB · paused by you',resumeLabel:'Resume'}),h(A.DownloadRow,{name:'SigLIP 2 so400m',detail:'2.28 GB',state:'checking',status:'Checking',value:80,progress:'Checking the files'}),h(A.DownloadRow,{name:'WD EVA02-Large v3',detail:'1.26 GB',state:'failed',status:'Failed check',action:'Try again'},'model.onnx is not the file the catalogue names. It was not used.'),h(A.DownloadRow,{name:'GPU pack',detail:'1.9 GB',state:'done',status:'Ready'}))""",
    "One download in a list: its name and sizes, its state in words, a bar while it runs, and pause and resume.",
    ["A `raised` row, `radius-md`. The name in the strong body weight, the sizes in mono, the state as a Status: `idle` while waiting, downloading or checking, `warn` paused, `ok` done, `danger` failed.",
     "The bar is a Progress under the line, `warn` while paused, with the counts and the time left under it.",
     "While it downloads the row has Pause; while paused, Resume. One more button may follow, such as `Try again` on a failed check.",
     "A line under the row says what failed or what comes next; on a failed row it is in `danger`.",
     "The words are the screen's: the row writes no text of its own."])

add("LicenceBlock", "Content", 300, [
    ("name", "string", "What the licence covers: a model, the runtime, a part of the GPU pack."),
    ("licence", "string", "The licence's short name or SPDX ID, such as `Apache-2.0`."),
    ("summary", "string", "One plain line on what it allows."),
    ("source", "string", "Where the files come from, in mono: repository and commit."),
    ("note", "string", "A warning in `warn`, such as `Non-commercial licence` or `Licence not clear`."),
    ("accepted", "string", "Shown in `ok` once accepted, such as `Accepted 30 Nov 2026`."),
    ("readLabel", "string", "Label of the plain button that shows the text, such as `Read the licence`."),
    ("onRead", "() => void", ""),
    ("cardLabel", "string", "Label of the plain button that opens the model card."),
    ("onCard", "() => void", ""),
    ("open", "boolean", "Show the text under the block."),
    ("children", "ReactNode", "The licence text, shown as written in a scrolling well while open."),
], """h('div',{style:{display:'flex',flexDirection:'column',gap:8,maxWidth:620}},h(A.LicenceBlock,{name:'PixAI tagger v0.9',licence:'Apache-2.0',summary:'Use, change and share it for anything, keeping its notices.',source:'deepghs/pixai-tagger-v0.9-onnx @ d8cf666',readLabel:'Read the licence',cardLabel:'Model card'}),h(A.LicenceBlock,{name:'cuDNN 9',licence:'NVIDIA cuDNN SLA',summary:'Proprietary. Used on this computer with an NVIDIA GPU; not shared further.',readLabel:'Hide the licence',open:true},'NVIDIA cuDNN SOFTWARE LICENSE AGREEMENT\\n\\nThis license agreement, including exhibits attached ("Agreement") is a legal agreement between you and NVIDIA Corporation ...'),h(A.LicenceBlock,{name:'my-tagger',licence:'CC-BY-NC-4.0',note:'Non-commercial licence',summary:'Added by hand. Not for any use that earns money.',readLabel:'Read the licence'}))""",
    "The terms of a download, shown before it starts and in About › Licences: the licence's name, a plain line, the source, and the text.",
    ["A `raised` block, `radius-md`. The name in the strong body weight, the licence's ID in a `chip` in mono beside it.",
     "Under it the plain line in `mute`, then the source in mono: repository and commit.",
     "A licence that is non-commercial or not clear carries a note in `warn`, in words. Once accepted, the date in `ok`.",
     "Plain buttons for the text and the model card. The text opens under the block, in mono on the `panel` ground, scrolling after 200px; it can be focused and read with the keys.",
     "The words are the screen's: the block writes no text of its own."])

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

dts = ["// Atelier Paper components: window.AtelierPaper", "import type { ReactNode } from 'react';", "",
       "export type IconName = " + " | ".join("'%s'" % n for n in ICON_NAMES) + ";", ""]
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
    open(rp, "w", encoding="utf-8", newline="\n").write(md)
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

Thirty-five coded components, each with a live example, its rules and its props on the Components page. They are React 18 components in one script, on the global `window.AtelierPaper`.

| Group | Components |
|---|---|
| Actions | Button, SegmentedControl, Switch, Checkbox |
| Inputs | Field, Picker, IconPicker, Slider, Chip |
| Navigation | Tabs, Breadcrumbs, SidebarRow, Menu |
| Content | GridTile, FolderTile, ListRow, Marked, Heading, SectionLabel, GroupHeader, PropertyList, RelationList, LicenceBlock, Disclosure, Badge, Status, Progress, Icon |
| Feedback | StatusPill, SelectionBar, Banner, Toast, Dialog, EmptyState, DownloadRow |

To use them, load `components/bundle.css`, then `components/bundle.js`, after React and ReactDOM 18. On a Design canvas, copy those two files and `tokens.json`; no provider is needed. The stylesheet reads the colour, radius and size tokens as CSS variables and falls back to the Paper values where a variable is not set, so it also works without `tokens.css`. Set the font (Geist, 13px) and text colour on the container: the components inherit both.

Rules that hold across all of them:

- Use the component wherever one exists; build only layout and screens in your own markup.
- One primary button per view. Everything else is quiet.
- Text the interface writes is in sentence case: a capital first letter, the rest lower. That covers headings, section labels, column headers, buttons and tool tabs. No all-capitals labels. Names the user owns (folders, files, tags, programs, model ids) are shown exactly as they are.
- The current item, wherever it is (sidebar, list, menu), is a `chip` fill; a 3px `accent` bar marks the one you are in.
- Filled chips were confirmed by a person; dashed outlined chips were proposed by a model.
- Shadows appear only on things that float: menus, dialogs and toasts.
- Keyboard focus is a 2px `panel` gap and a 2px `accent` ring.

"""
s = s[:a] + new + s[b:]
s = s.replace("Inline stroke icons, 16px, 1.5px stroke, in the text colour.", "Use the `Icon` component: stroke icons, 16px, 1.5px stroke, in the text colour.")
open(p, "w", encoding="utf-8", newline="\n").write(s)
print(len(P), "components;", len(css), "bytes css")
