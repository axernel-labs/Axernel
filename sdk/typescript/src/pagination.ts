const PAGE_SIZE = 100;

interface Page<Item> {
  items: Item[];
  totalPages: number;
}

type PageQuery = { page: number; page_size: number };

export async function* paginate<Item>(
  fetchPage: (query: PageQuery) => Promise<Page<Item>>,
): AsyncGenerator<Item> {
  for (let page = 1; ; page++) {
    const result = await fetchPage({ page, page_size: PAGE_SIZE });

    if (!Number.isInteger(result.totalPages) || result.totalPages < 0) {
      throw new Error("Axernel returned an invalid page count.");
    }

    yield* result.items;

    if (page >= result.totalPages) {
      return;
    }
  }
}
