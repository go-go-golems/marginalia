// An SVG of a text or a comment. It comes as an image, in which nothing runs and nothing
// can be pressed. If there is something to link in it, a copy takes the place of the image:
// with elements and attributes from a list, and apart from the styles and ids of the page.
import { type Drawing, link, same, SVG, XLINK } from './drawing.ts';
import type { Context } from './world.ts';

const list = (s: string) => new Set(s.trim().split(/\s+/));
// What is not here goes with everything in it. <title> would show a hint beside our card,
// and <foreignObject> can have any HTML in it
const ELEMENTS = list(`svg g a defs symbol use switch image style
  path rect circle ellipse line polyline polygon text tspan textPath
  linearGradient radialGradient stop pattern marker clipPath mask filter
  feBlend feColorMatrix feComponentTransfer feComposite feConvolveMatrix
  feDiffuseLighting feDisplacementMap feDistantLight feDropShadow feFlood feFuncA
  feFuncB feFuncG feFuncR feGaussianBlur feMerge feMergeNode feMorphology feOffset
  fePointLight feSpecularLighting feSpotLight feTile feTurbulence
  animate animateMotion animateTransform mpath set`);
const ATTRIBUTES = list(`id class style lang role aria-label aria-hidden
  x y width height rx ry r cx cy fx fy fr x1 y1 x2 y2 dx dy rotate d points
  pathLength textLength lengthAdjust startOffset method spacing side
  viewBox preserveAspectRatio transform transform-origin
  fill fill-opacity fill-rule stroke stroke-dasharray stroke-dashoffset
  stroke-linecap stroke-linejoin stroke-miterlimit stroke-opacity stroke-width
  color opacity display visibility overflow cursor pointer-events paint-order
  clip-path clip-rule mask filter mix-blend-mode isolation vector-effect
  marker marker-start marker-mid marker-end
  shape-rendering text-rendering image-rendering color-rendering
  color-interpolation color-interpolation-filters
  font font-family font-size font-size-adjust font-stretch font-style
  font-variant font-weight letter-spacing word-spacing text-anchor
  text-decoration dominant-baseline alignment-baseline baseline-shift
  writing-mode direction unicode-bidi white-space
  gradientUnits gradientTransform spreadMethod offset stop-color stop-opacity
  patternUnits patternContentUnits patternTransform clipPathUnits maskUnits
  maskContentUnits markerUnits markerWidth markerHeight refX refY orient
  filterUnits primitiveUnits in in2 result stdDeviation mode type values
  operator k1 k2 k3 k4 scale xChannelSelector yChannelSelector tableValues slope
  intercept amplitude exponent order kernelMatrix divisor bias targetX targetY
  edgeMode preserveAlpha surfaceScale diffuseConstant specularConstant
  specularExponent azimuth elevation pointsAtX pointsAtY pointsAtZ z
  limitingConeAngle baseFrequency numOctaves seed stitchTiles flood-color
  flood-opacity lighting-color radius
  attributeName from to by begin dur end min max restart repeatCount repeatDur
  calcMode keyTimes keySplines keyPoints path additive accumulate
  systemLanguage requiredExtensions`);
// of a picture in the drawing: only one that is in the address itself
const PIXELS = /^data:image\/(png|jpeg|gif|webp)[;,]/i;

// styles: those that stand in the drawing
function copy(from: Element, styles: string[]): SVGElement | null {
  const name = from.localName;
  if (from.namespaceURI !== SVG || !ELEMENTS.has(name)) return null;
  if (name === 'style') {
    styles.push(from.textContent);
    return null;
  }
  // an animation could write an address into a link that we have looked at
  if (/href/i.test(from.getAttribute('attributeName') ?? '')) return null;
  const e = document.createElementNS(SVG, name) as SVGElement;
  for (const { name, value, namespaceURI } of from.attributes)
    if (!namespaceURI && ATTRIBUTES.has(name)) e.setAttribute(name, value);
    else if (name === 'xml:space') e.setAttributeNS(namespaceURI, name, value);
  const url =
    from.getAttribute('href') ?? from.getAttributeNS(XLINK, 'href') ?? '';
  // that of an <a> is looked at in link(…)
  if (name === 'a' || (/image/i.test(name) ? PIXELS : /^#/).test(url.trim()))
    e.setAttribute('href', url.trim());
  for (const x of from.childNodes)
    if (x instanceof Element) e.append(copy(x, styles) ?? '');
    else if (x instanceof Text) e.append(x.data); // CDATA, too
  return e;
}

// the source of an image that is in its address
function sourceOf(img: HTMLImageElement | null) {
  const s = /^data:image\/svg\+xml,(.*)$/s.exec(img?.getAttribute('src') ?? '');
  try {
    return s ? decodeURIComponent(s[1]!) : '';
  } catch {
    return '';
  }
}
const MOST = 500_000; // letters. As an image, a very large one is drawn faster
function read(source: string) {
  if (!source || source.length > MOST) return null;
  const root = new DOMParser().parseFromString(
      source,
      'image/svg+xml',
    ).documentElement,
    styles: string[] = [];
  if (root.querySelector('parsererror')) return null;
  const svg = copy(root, styles);
  return svg?.localName === 'svg' ? { svg, styles } : null;
}
// An image without a viewBox becomes smaller with its frame, and an <svg> would be cut off.
// Otherwise the two have the same size
function fit(svg: SVGElement, img: HTMLImageElement) {
  const [w, h] = ['width', 'height'].map(
    k => /^\s*([\d.]+)(px)?\s*$/.exec(svg.getAttribute(k) ?? '')?.[1],
  );
  if (!svg.hasAttribute('viewBox') && w && h)
    svg.setAttribute('viewBox', `0 0 ${w} ${h}`);
  svg.setAttribute('role', 'group');
  svg.setAttribute('aria-label', img.alt);
}

const sheet = (css: string) => {
  const s = new CSSStyleSheet();
  s.replaceSync(css);
  return s;
};
// Two roots, one in the other. An image takes nothing from the page, and nothing in it can
// leave its frame: that is the outer one. The styles of the drawing are in the inner one.
// With :host they reach the element around them, and that has to be one in the frame.
const FRAME = ':host { all: initial; display: block; contain: content }',
  LOOK = `
  :host > svg { display: block; max-width: 100%; height: auto; margin: 0 auto }
  a { cursor: pointer }
  a text, text a { text-decoration: underline; text-underline-offset: 3px;
    text-decoration-color: color-mix(in srgb, currentColor 45%, transparent) }
  a:hover text, text a:hover { text-decoration-color: currentColor }
  a:focus-visible { outline: 2px solid Highlight }`;

export class SVGPicture extends HTMLElement implements Drawing {
  private ctx: Context | undefined;
  private inner: ShadowRoot | undefined;
  get context() {
    return this.ctx!;
  }
  set context(ctx) {
    if (same(this.ctx, ctx)) return;
    this.ctx = ctx;
    const img = this.querySelector('img'),
      it = read(sourceOf(img));
    if (!it || !link(it.svg, ctx)) {
      // what is written in the element, and that is the image
      this.shadowRoot?.replaceChildren(document.createElement('slot'));
      return;
    }
    fit(it.svg, img!);
    const inner = (this.inner ??= this.room());
    // in an image, :root is the <svg>
    inner.adoptedStyleSheets = [LOOK, ...it.styles].map(s =>
      sheet(s.replace(/:root\b/g, ':host > svg')),
    );
    inner.replaceChildren(it.svg);
    this.shadowRoot!.replaceChildren(inner.host);
  }
  private room() {
    const inner = document.createElement('div').attachShadow({ mode: 'open' });
    this.attachShadow({ mode: 'open' }).adoptedStyleSheets = [sheet(FRAME)];
    // From outside, the pointer stays on this element when it goes from one thing in it to
    // another, and the page does not hear of it. shell/pointer.ts waits for this event
    inner.addEventListener('pointerover', e => {
      const from = (e as PointerEvent).relatedTarget;
      if (from instanceof Node && inner.contains(from))
        this.dispatchEvent(
          new CustomEvent('inside', { bubbles: true, detail: e }),
        );
    });
    return inner;
  }
}
