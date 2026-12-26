import { expect, test } from '@playwright/test';

test.describe('FeatureControl E2E', () => {
  test('full flag lifecycle: create, persist, evaluate, toggle kill switch, search, delete, responsive', async ({ page }) => {
    const consoleErrors: string[] = [];
    const pageErrors: string[] = [];
    page.on('console', (msg) => {
      if (msg.type() === 'error') consoleErrors.push(msg.text());
    });
    page.on('pageerror', (err) => pageErrors.push(err.message));

    await page.goto('/');
    await expect(page.getByRole('heading', { name: 'FeatureControl' })).toBeVisible();
    await expect(page.locator('tr', { hasText: 'new_checkout_v2' })).toBeVisible();

    const key = `e2e_flag_${Date.now()}`;
    await page.getByRole('textbox', { name: 'Flag Key' }).fill(key);
    await page.getByLabel('Description').fill('Playwright E2E progressive rollout');
    await page.getByLabel('Rollout (%)').fill('50');
    await page.getByLabel('Target Segment').fill('ENTERPRISE');
    await page.getByRole('button', { name: 'Save Flag' }).click();

    await expect(page.getByText(`Flag ${key} saved at 50% rollout.`)).toBeVisible();
    await page.reload();

    const row = page.locator('tr', { hasText: key });
    await expect(row).toBeVisible();
    await expect(row.getByText('ENABLED')).toBeVisible();

    // Evaluate flag for ENTERPRISE segment -> TRUE (TARGET_SEGMENT_MATCH)
    await page.getByLabel('Evaluate Flag Key').selectOption(key);
    await page.getByLabel('User Segment').fill('ENTERPRISE');
    await page.getByRole('button', { name: 'Evaluate Flag' }).click();
    await expect(page.getByText('TARGET_SEGMENT_MATCH')).toBeVisible();

    // Toggle kill switch -> KILLED and persists across reload
    await row.getByRole('button', { name: 'Toggle' }).click();
    await expect(row.getByText('KILLED')).toBeVisible();
    await page.reload();
    await expect(page.locator('tr', { hasText: key }).getByText('KILLED')).toBeVisible();

    // Evaluate while killed -> FALSE (KILL_SWITCH_OFF)
    await page.getByLabel('Evaluate Flag Key').selectOption(key);
    await page.getByRole('button', { name: 'Evaluate Flag' }).click();
    await expect(page.getByText('KILL_SWITCH_OFF')).toBeVisible();

    // Search & Delete cleanup
    await page.getByLabel('Search flags').fill(key);
    await expect(page.locator('tr', { hasText: key })).toBeVisible();
    await page.locator('tr', { hasText: key }).getByRole('button', { name: 'Delete' }).click();
    await expect(page.getByText(`Deleted flag ${key}.`)).toBeVisible();
    await page.getByLabel('Search flags').fill('');
    await page.reload();
    await expect(page.locator('tr', { hasText: key })).toHaveCount(0);

    // Responsive viewports & screenshots
    for (const vp of [
      { name: 'desktop', width: 1280, height: 800 },
      { name: 'tablet', width: 768, height: 1024 },
      { name: 'mobile', width: 375, height: 812 },
    ]) {
      await page.setViewportSize({ width: vp.width, height: vp.height });
      await expect(page.getByRole('heading', { name: 'FeatureControl' })).toBeVisible();
      const overflow = await page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth);
      expect(overflow).toBe(false);
      await page.screenshot({ path: `../test-results/screenshots/featurecontrol-${vp.name}.png`, fullPage: true });
    }

    expect(consoleErrors).toEqual([]);
    expect(pageErrors).toEqual([]);
  });

  test('displays validation error on invalid flag_key', async ({ page }) => {
    const pageErrors: string[] = [];
    page.on('pageerror', (err) => pageErrors.push(err.message));

    await page.goto('/');
    await page.getByRole('textbox', { name: 'Flag Key' }).fill('INVALID KEY!');
    await page.getByLabel('Description').fill('Invalid key test');
    await page.getByRole('button', { name: 'Save Flag' }).click();
    await expect(page.getByRole('alert')).toContainText('lowercase');
    expect(pageErrors).toEqual([]);
  });
});
