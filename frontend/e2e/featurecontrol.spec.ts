import { test, expect } from '@playwright/test';

test('FeatureControl creates flag and updates registry', async ({ page }) => {
  await page.goto('/');
  await expect(page.getByRole('heading', { name: 'FeatureControl' })).toBeVisible();
  await expect(page.getByText('Feature Flag Registry')).toBeVisible();

  await page.getByRole('button', { name: 'Save Flag' }).click();
  await expect(page.getByText('Flag billing_v3_ui saved at 40% rollout.')).toBeVisible();
});
