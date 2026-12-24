import { NotFoundError } from "./errors.js";

interface NamedResource {
  readonly id: string;
  readonly name: string;
}

export async function findByName<Item extends NamedResource>(
  items: AsyncIterable<Item>,
  kind: string,
  name: string,
): Promise<Item> {
  const matches: Item[] = [];
  for await (const item of items) {
    if (item.name === name) {
      matches.push(item);
    }
  }

  const [match] = matches;
  if (!match) {
    throw new NotFoundError(`No ${kind} named "${name}".`);
  }
  if (matches.length > 1) {
    const ids = matches.map((item) => item.id).join(", ");
    throw new Error(`Multiple ${kind}s named "${name}". Select by ID (${ids}).`);
  }
  return match;
}
