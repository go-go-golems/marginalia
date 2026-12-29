// Draws the ```mermaid blocks of a document. markdown.ts writes each as
// <mermaid-picture> with its source inside. So without this, or if the source is
// wrong, one can still read it. The library is loaded with the first diagram.
import type { Mermaid } from 'mermaid';

let library: Promise<Mermaid> | undefined;
const load = () => (library ??= import('mermaid').then(m => m.default));

// It calculates with colours, so it needs numbers and not the names of ours.
function colour(name: string) {
  const e = document.body.appendChild(document.createElement('i'));
  e.style.color = `var(--${name})`;
  const c = getComputedStyle(e).color;
  e.remove();
  return c;
}
function settings(): Parameters<Mermaid['initialize']>[0] {
  const paper = colour('paper'),
    panel = colour('panel'),
    line = colour('line'),
    ink = colour('ink'),
    quiet = colour('quiet');
  return {
    startOnLoad: false,
    securityLevel: 'strict',
    theme: 'base',
    fontFamily: getComputedStyle(document.body).fontFamily,
    sequence: { mirrorActors: false, messageMargin: 30, useMaxWidth: true },
    themeVariables: {
      fontSize: '14px',
      background: paper,
      primaryColor: panel,
      primaryBorderColor: quiet,
      primaryTextColor: ink,
      secondaryColor: panel,
      tertiaryColor: paper,
      tertiaryBorderColor: line,
      lineColor: quiet,
      textColor: ink,
      actorBkg: panel,
      actorBorder: quiet,
      actorTextColor: ink,
      actorLineColor: line,
      signalColor: quiet,
      signalTextColor: ink,
      labelBoxBkgColor: panel,
      labelBoxBorderColor: line,
      labelTextColor: ink,
      loopTextColor: ink,
      noteBkgColor: paper,
      noteBorderColor: colour('note'),
      noteTextColor: quiet,
      activationBkgColor: line,
      activationBorderColor: colour('link'),
      sequenceNumberColor: paper,
    },
  };
}

let count = 0;
class Picture extends HTMLElement {
  private source: string | undefined;
  connectedCallback() {
    this.source ??= this.textContent ?? '';
    void this.draw();
  }
  async draw() {
    try {
      const mermaid = await load();
      mermaid.initialize(settings());
      const { svg } = await mermaid.render('drawn' + ++count, this.source!);
      this.innerHTML = svg;
      this.dataset.drawn = 'yes';
    } catch (e) {
      const pre = document.createElement('pre');
      pre.textContent = `This diagram has a mistake: ${(e as Error).message}\n\n${this.source}`;
      this.replaceChildren(pre);
      this.dataset.drawn = 'no';
    }
  }
}
export function drawDiagrams() {
  customElements.define('mermaid-picture', Picture);
  const again = () =>
    document
      .querySelectorAll<Picture>('mermaid-picture')
      .forEach(p => void p.draw());
  matchMedia('(prefers-color-scheme: dark)').addEventListener('change', again);
  new MutationObserver(again).observe(document.documentElement, {
    attributeFilter: ['data-theme'],
  });
}
