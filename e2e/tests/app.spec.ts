import AxeBuilder from '@axe-core/playwright';
import { APIRequestContext, expect, Page, test } from '@playwright/test';

// These run the real app: browser, web server, API and database. Only Open
// Library is a stand-in, which gives answers recorded from the real one.

let pageProblems: string[];

test.beforeEach(async ({ page, request }) => {
  pageProblems = [];
  page.on('pageerror', (error) => pageProblems.push(String(error)));
  page.on('console', (m) => {
    // Refused requests and the covers blocked below also show up as errors.
    if (m.type() === 'error' && !m.text().startsWith('Failed to load resource')) pageProblems.push(m.text());
  });
  await page.route('https://covers.openlibrary.org/**', (route) => route.abort());
  const { entries } = await (await request.get('/api/v1/entries')).json();
  for (const { id } of entries) await request.delete(`/api/v1/entries/${id}`);
  const { labels } = await (await request.get('/api/v1/tags')).json();
  for (const { id } of labels) await request.delete(`/api/v1/tags/${id}`);
});

test.afterEach(() => expect(pageProblems).toEqual([]));

async function given(request: APIRequestContext, ...titles: string[]) {
  for (const title of titles) {
    const res = await request.post('/api/v1/entries', { data: { book: { title, authors: ['Test Author'] } } });
    expect(res.ok()).toBe(true);
  }
}

const titles = (page: Page) => page.locator('.book h2');

async function expectNoAccessibilityProblems(page: Page) {
  const { violations } = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21aa', 'wcag22aa']).analyze();
  expect(violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.target).join(', ')}`)).toEqual([]);
}

async function expectNoSidewaysScrolling(page: Page) {
  const extra = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth);
  expect(extra).toBeLessThanOrEqual(0);
}

test('add a book by title, choosing from matches with ISBNs', async ({ page }) => {
  await page.goto('/');
  await expect(page.getByText('No books to read yet')).toBeVisible();
  await page.getByLabel('Title or ISBN of a book to add').fill('the left hand of darkness');
  await page.getByRole('button', { name: 'Find' }).first().click();

  const first = page.locator('.match').first();
  await expect(first).toContainText('Ursula K. Le Guin');
  await expect(first).toContainText('ISBN 9780441478125');
  await expect(first).toContainText('First published 1969');
  await expectNoAccessibilityProblems(page);
  await expectNoSidewaysScrolling(page);

  await page.getByLabel('Source of the recommendation').fill('Sam');
  await page.getByLabel('Link to the source').fill('sam.example/books');
  await page.getByRole('button', { name: 'Add The Left Hand of Darkness by Ursula K. Le Guin' }).click();
  await expect(page).toHaveURL(/to-read/);
  const book = page.locator('.book');
  await expect(book).toContainText('The Left Hand of Darkness');
  await expect(book).toContainText('Science Fiction');
  await expect(book).toContainText('From Sam');
  await expect(book.getByRole('link', { name: 'Sam' })).toHaveAttribute('href', 'https://sam.example/books');
  await expectNoAccessibilityProblems(page);

  // Looking it up again shows that it is already there.
  await page.goto('/add?title=the+left+hand+of+darkness');
  await expect(first).toContainText('On your To read list');
});

test('choose another edition', async ({ page }) => {
  await page.goto('/add?title=the+left+hand+of+darkness');
  await page.getByRole('button', { name: '92 editions' }).click();
  await page.getByRole('button', { name: /9781399638319/ }).click();
  await page.getByRole('link', { name: 'Add your own details' }).click();
  await page.getByText('Edit book details').click();
  await expect(page.getByLabel('ISBN-13')).toHaveValue('9781399638319');
  await expect(page.getByLabel('Pages')).toHaveValue('336');
  // These belong to the book, not the edition, so they are kept.
  await expect(page.getByLabel('First published')).toHaveValue('1969');
  await expect(page.getByLabel(/^Authors/)).toHaveValue('Ursula K. Le Guin');
});

test('add a book the sources don’t know, and see when they are down', async ({ page }) => {
  await page.goto('/add?title=My+Aunt%27s+Memoir');
  await expect(page.getByText('No book with that title was found')).toBeVisible();
  await page.getByRole('button', { name: 'Add “My Aunt\'s Memoir” as typed' }).click();
  await expect(titles(page)).toHaveText(["My Aunt's Memoir"]);

  await page.goto('/add?title=unavailable');
  await expect(page.getByText("The book sources can't be reached right now.")).toBeVisible();
});

test('rank by dragging, and the order is kept', async ({ page, request }) => {
  await given(request, 'Alpha', 'Bravo', 'Charlie', 'Delta');
  await page.goto('/to-read');
  await expect(titles(page)).toHaveText(['Alpha', 'Bravo', 'Charlie', 'Delta']);

  const handle = page.locator('.book', { hasText: 'Delta' }).locator('.handle');
  const target = page.locator('.book', { hasText: 'Alpha' });
  const from = (await handle.boundingBox())!;
  const to = (await target.boundingBox())!;
  await page.mouse.move(from.x + from.width / 2, from.y + from.height / 2);
  await page.mouse.down();
  await page.mouse.move(from.x + from.width / 2, from.y - 20, { steps: 5 });
  const saved = page.waitForResponse((r) => r.url().endsWith('/move') && r.ok());
  await page.mouse.move(from.x + from.width / 2, to.y + 8, { steps: 15 });
  await page.mouse.up();
  await saved;
  await expect(titles(page)).toHaveText(['Delta', 'Alpha', 'Bravo', 'Charlie']);
  await page.reload();
  await expect(titles(page)).toHaveText(['Delta', 'Alpha', 'Bravo', 'Charlie']);
});

test('rank with the buttons, also while filtering', async ({ page, request }) => {
  await given(request, 'Red One', 'Blue Two', 'Red Three', 'Blue Four');
  await page.goto('/to-read');
  await page.getByRole('button', { name: 'Move Blue Four to top' }).click();
  await expect(titles(page)).toHaveText(['Blue Four', 'Red One', 'Blue Two', 'Red Three']);
  await page.getByRole('button', { name: 'Move Blue Four down' }).click();
  await expect(titles(page)).toHaveText(['Red One', 'Blue Four', 'Blue Two', 'Red Three']);

  // Up means past the book above it on screen, not past a hidden one.
  await page.getByLabel('Search this list').fill('red');
  await expect(titles(page)).toHaveText(['Red One', 'Red Three']);
  await page.getByRole('button', { name: 'Move Red Three up' }).click();
  await expect(titles(page)).toHaveText(['Red Three', 'Red One']);
  await page.getByLabel('Search this list').fill('');
  await expect(titles(page)).toHaveText(['Red Three', 'Red One', 'Blue Four', 'Blue Two']);
});

test('read a book from start to finish and record details', async ({ page, request }) => {
  await given(request, 'Middlemarch', 'Persuasion');
  await page.goto('/to-read');
  await page.locator('.book', { hasText: 'Middlemarch' }).getByRole('button', { name: 'Start reading' }).click();
  await expect(titles(page)).toHaveText(['Persuasion']);
  await page.getByRole('link', { name: /^Reading now/ }).click();
  await page.getByRole('button', { name: 'Finished today' }).click();
  await page.getByRole('link', { name: 'Rate it or add notes' }).click();

  const details = page.getByRole('complementary', { name: 'Book details' });
  await expect(details.getByRole('heading', { name: 'Middlemarch' })).toBeFocused();
  await details.getByRole('button', { name: '4 out of 5' }).click();
  await expect(details.getByText('Saved')).toBeVisible();
  await details.getByLabel('Tags').fill('book club');
  await details.getByRole('button', { name: 'Add' }).last().click();
  await expect(details.getByRole('button', { name: 'Remove book club' })).toBeVisible();
  await details.getByLabel('Notes').fill('Worth every page.');
  await details.getByLabel('Date read').fill('2026-11-30');
  await details.getByLabel('Date read').blur();
  await expect(page.locator('.book')).toContainText('November 30, 2026');
  await expect(details.getByRole('link', { name: 'ThriftBooks' })).toHaveAttribute(
    'href',
    'https://www.thriftbooks.com/browse/?b.search=Middlemarch%20Test%20Author',
  );
  await expectNoAccessibilityProblems(page);
  await expectNoSidewaysScrolling(page);

  await page.reload();
  await expect(details.getByLabel('Notes')).toHaveValue('Worth every page.');
  await page.keyboard.press('Escape');
  await expect(details).toBeHidden();
  await expect(page.locator('.book')).toContainText('book club');
});

test('entering a date read moves a book to Read', async ({ page, request }) => {
  await given(request, 'Emma');
  await page.goto('/to-read');
  await page.getByRole('link', { name: 'Emma' }).click();
  await page.getByLabel('Date read').fill('2025-05-05');
  await page.getByLabel('Date read').blur();
  await expect(page.getByLabel('Read', { exact: true })).toBeChecked();
  await expect(page.getByText('No books to read yet')).toBeAttached();
});

test('a change that isn’t valid is explained and not saved', async ({ page, request }) => {
  await given(request, 'Emma');
  await page.goto('/to-read');
  await page.getByRole('link', { name: 'Emma' }).click();
  await page.getByText('Edit book details').click();
  await page.getByLabel('ISBN-13').fill('123');
  await page.getByLabel('ISBN-13').blur();
  await expect(page.getByText(/Not saved.*isn't a valid 13-digit ISBN/)).toBeVisible();
});

test('see which books lack details', async ({ page, request }) => {
  await given(request, 'Piranesi');
  await page.goto('/to-read');
  await page.getByRole('link', { name: '1 book lacks some details' }).click();
  await expect(page.getByText('1 of your 1 book lacks at least one detail')).toBeVisible();
  await expect(page.getByText('Book sources in use: Open Library.')).toBeVisible();
  await expect(page.locator('.match')).toContainText('publisher');
  await expectNoAccessibilityProblems(page);
  await expectNoSidewaysScrolling(page);

  await page.getByRole('link', { name: 'Piranesi' }).click();
  await page.getByText('Edit book details').click();
  await page.getByLabel('Publisher').fill('Bloomsbury');
  await page.getByLabel('Publisher').blur();
  await expect(page.getByText('Saved', { exact: true })).toBeVisible();
  await page.goto('/missing');
  await expect(page.locator('.match')).toContainText('Missing: ');
  await expect(page.locator('.match')).not.toContainText('publisher');
});

test('look up missing details without changing what is there', async ({ page, request }) => {
  await given(request, 'A book without an ISBN');
  const book = { title: 'My own title', authors: ['Ursula K. Le Guin'], isbn13: '9780441478125' };
  await request.post('/api/v1/entries', { data: { book, notes: 'Lent to Sam' } });
  await page.goto('/missing');
  await expect(page.getByText('1 book has no ISBN, so fill it in by hand.')).toBeVisible();
  await page.getByRole('button', { name: 'Look up missing details' }).click();
  await expect(page.getByText('Added details to 1 book.')).toBeVisible({ timeout: 20_000 });
  await expectNoAccessibilityProblems(page);
  await expectNoSidewaysScrolling(page);

  await page.goto('/to-read');
  const mine = page.locator('.book', { hasText: 'My own title' });
  await expect(mine).toContainText('1969');
  await expect(mine).toContainText('Science Fiction');
  await mine.getByRole('link', { name: 'My own title' }).click();
  await expect(page.getByLabel('Notes')).toHaveValue('Lent to Sam');
  await page.getByText('Edit book details').click();
  await expect(page.getByLabel('Publisher')).toHaveValue('Ace');
});

test('tell only Amazon where a click comes from', async ({ page, context, request, baseURL }) => {
  await given(request, 'Piranesi');
  const referrers: Record<string, string | undefined> = {};
  await context.route(/amazon|powells|thriftbooks/, async (route) => {
    referrers[new URL(route.request().url()).hostname] = (await route.request().allHeaders())['referer'];
    await route.fulfill({ contentType: 'text/html', body: '<title>Store</title>' });
  });
  await page.goto('/to-read');
  await page.getByRole('link', { name: 'Piranesi' }).click();
  for (const store of ['Amazon', 'Powell’s', 'ThriftBooks']) {
    const opened = context.waitForEvent('page');
    await page.getByRole('link', { name: store }).click();
    const tab = await opened;
    await expect(tab).toHaveTitle('Store');
    await tab.close();
  }
  expect(referrers).toEqual({
    'www.amazon.com': `${new URL(baseURL!).origin}/`,
    'www.powells.com': undefined,
    'www.thriftbooks.com': undefined,
  });
});

test('import a CSV that Claude prepared', async ({ page, request }) => {
  await given(request, 'Piranesi');
  await request.post('/api/v1/entries', { data: { book: { title: 'Gaudy night', authors: ['Dorothy L. Sayers'] } } });
  await page.goto('/import');
  await expectNoAccessibilityProblems(page);
  await page.getByLabel('CSV or text file').setInputFiles({
    name: 'list.csv',
    mimeType: 'text/csv',
    buffer: Buffer.from(
      'title,author,isbn,source,link,notes\n' +
        '"Thinking, Fast and Slow",Daniel Kahneman,,Reading list from XYZ,https://xyz.example/list,Dense\n' +
        'Gaudy Night,Dorothy L. Sayers,,Reading list from XYZ,,\n' +
        'Power Broker,Someone Else,,Reading list from XYZ,,\n' +
        'A Zine Nobody Knows,,,Reading list from XYZ,,\n',
    ),
  });
  await expect(page.getByText(/4 books found/)).toBeVisible({ timeout: 20_000 });
  const row = (text: string) => page.locator('.match', { hasText: text });
  await expect(row('Kahneman').getByRole('checkbox')).toBeChecked();
  await expect(row('Gaudy').getByRole('checkbox')).toBeDisabled();
  await expect(row('Gaudy')).toContainText('Already on your To read list');
  await expect(row('Someone Else').getByRole('checkbox')).not.toBeChecked();
  await expect(row('Someone Else')).toContainText('Is this right? The list says “Power Broker” by Someone Else.');
  await expect(row('Zine').getByRole('checkbox')).toBeChecked();
  await expectNoAccessibilityProblems(page);
  await expectNoSidewaysScrolling(page);

  await page.getByRole('button', { name: /^Add \d books?$/ }).click();
  await expect(page.locator('.book', { hasText: 'Thinking' })).toContainText('From Reading list from XYZ');
  await expect(page.locator('.book', { hasText: 'Zine' })).toBeVisible();
  const source = page.getByRole('link', { name: 'Reading list from XYZ' });
  await expect(source).toHaveCount(1);
  await expect(source).toHaveAttribute('href', 'https://xyz.example/list');

  // The book that came without a link can get it from the one that has it.
  await page.getByRole('link', { name: /^Thinking/ }).click();
  await expectNoAccessibilityProblems(page);
  const panel = page.locator('app-book-details');
  expect(await panel.evaluate((e) => e.scrollWidth - e.clientWidth)).toBeLessThanOrEqual(0);
  await page.getByRole('button', { name: 'Add this link to the 1 other book from this source' }).click();
  await expect(page.getByText('Saved', { exact: true })).toBeVisible();
  await expect(page.getByRole('button', { name: /^Add this link/ })).toHaveCount(0);
  await page.goto('/to-read');
  await expect(source).toHaveCount(2);
});

test('import pasted text, naming the source', async ({ page }) => {
  await page.goto('/import');
  await page.getByLabel('Or paste the text').fill('My favourites!\n1. Piranesi by Susanna Clarke\n2. Pachinko – Min Jin Lee');
  await page.getByRole('button', { name: 'Find the books' }).click();
  await page.getByLabel('Where is this list from?').fill('Reading list from XYZ');
  await page.getByLabel('Link to the list').fill('https://xyz.example/list');
  await expect(page.getByText('1 line left out')).toBeVisible();
  await page.getByRole('button', { name: 'Add 2 books' }).click({ timeout: 20_000 });
  await expect(titles(page)).toHaveText(['Piranesi', 'Pachinko']);
  await expect(page.locator('.book').first()).toContainText('From Reading list from XYZ');
  await expect(page.getByRole('link', { name: 'Reading list from XYZ' })).toHaveCount(2);
});

test('manage tags', async ({ page, request }) => {
  await request.post('/api/v1/entries', { data: { book: { title: 'Emma' }, tags: ['Classics'] } });
  await page.goto('/labels');
  await page.getByLabel('Name of Classics').fill('Old favourites');
  await page.getByLabel('Name of Classics').blur();
  await expect(page.getByLabel('Name of Old favourites')).toBeVisible();
  await expectNoAccessibilityProblems(page);
  await expectNoSidewaysScrolling(page);
  await page.getByRole('button', { name: 'Delete Old favourites' }).click();
  await page.getByRole('button', { name: 'Delete', exact: true }).click();
  await expect(page.getByLabel('Name of Old favourites')).toHaveCount(0);
  await page.goto('/to-read');
  await expect(titles(page)).toHaveText(['Emma']);
});

test('the list works at this screen size', async ({ page, request }, info) => {
  await given(request, 'Alpha', 'Bravo');
  await page.goto('/to-read');
  await expect(titles(page)).toHaveCount(2);
  await expectNoAccessibilityProblems(page);
  await expectNoSidewaysScrolling(page);

  await page.getByRole('link', { name: 'Alpha' }).click();
  const panel = (await page.getByRole('complementary', { name: 'Book details' }).boundingBox())!;
  const width = page.viewportSize()!.width;
  if (info.project.name === 'phone') expect(panel.width).toBe(width);
  else expect(panel.width).toBeLessThan(width);
  if (info.project.name === 'phone') {
    await page.getByRole('button', { name: 'Close details' }).click();
    const lists = (await page.getByRole('navigation', { name: 'Lists' }).boundingBox())!;
    expect(lists.y + lists.height).toBeCloseTo(page.viewportSize()!.height, 0);
  }
});
