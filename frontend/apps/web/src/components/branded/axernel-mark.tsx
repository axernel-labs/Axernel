import { cn } from "@/lib/utils";

const ARM = "M1 1H4V3H6V6H3V4H1Z";
const E = "M298 -14Q224 -14 167.5 17.5Q111 49 79.5 106.5Q48 164 48 241L48 253Q48 331 79 388.5Q110 446 166 477.5Q222 509 295 509Q368 509 421.5 477Q475 445 505 388Q535 331 535 255L535 213L168 213Q170 158 208 124Q246 90 301 90Q356 90 382.5 113.5Q409 137 423 167L520 117Q506 90 479.5 59.5Q453 29 409 7.5Q365 -14 298 -14ZM169 302L415 302Q411 349 378.5 377Q346 405 294 405Q241 405 209 377Q177 349 169 302Z";

const LETTERS = [
  { x: -19, d: "M19 0L208 700L425 700L614 0L486 0L446 158L188 158L147 0ZM217 272L416 272L325 622L308 622Z" },
  { x: 612, d: "M29 0L211 250L31 495L169 495L287 326L305 326L423 495L561 495L381 250L563 0L424 0L305 172L287 172L169 0Z" },
  { x: 1136, d: E },
  { x: 1679, d: "M72 0L72 495L189 495L189 438L206 438Q217 469 243 483Q269 497 304 497L364 497L364 391L302 391Q253 391 222 365Q191 339 191 285L191 0Z" },
  { x: 2036, d: "M72 0L72 495L189 495L189 427L206 427Q219 454 252.5 478.5Q286 503 355 503Q412 503 455.5 477Q499 451 523.5 405Q548 359 548 296L548 0L429 0L429 287Q429 345 400 374Q371 403 319 403Q259 403 225 363.5Q191 324 191 251L191 0Z" },
  { x: 2616, d: E },
  { x: 3159, d: "M72 0L72 700L191 700L191 0Z" },
];

/** The Axernel lockup, from `brand/selected/axernel-logo.svg`. `size` is its
 *  height; a multiple of 8 keeps the mark's 16-unit grid sharp. */
export function AxernelMark({ size = 24, className }: { size?: number; className?: string }) {
  return (
    <svg
      role="img"
      aria-label="Axernel"
      viewBox="0 0 447 100"
      width={size * 4.47}
      height={size}
      className={cn("block shrink-0 fill-foreground", className)}
    >
      <g transform="scale(6.25)">
        {[0, 90, 180, 270].map((angle) => (
          <path key={angle} transform={`rotate(${angle} 8 8)`} d={ARM} />
        ))}
        <path className="fill-brand" d="M6 6H10V10H6Z" />
      </g>
      <g transform="translate(116 83.627) scale(0.098039 -0.098039)">
        {LETTERS.map(({ x, d }) => (
          <path key={x} transform={`translate(${x} 0)`} d={d} />
        ))}
      </g>
    </svg>
  );
}
