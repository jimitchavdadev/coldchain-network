import { test, expect } from '@playwright/test';

test('ColdChain Network loads custody ledger and records handover', async ({ page }) => {
  await page.goto('/');
  await expect(page.getByRole('heading', { name: 'ColdChain Network' })).toBeVisible();
  await expect(page.getByText('Custody Ledger & Handovers')).toBeVisible();

  await page.getByRole('button', { name: 'Record Handover' }).click();
  await expect(page.getByText('Handover signed for SHP-BIO-701')).toBeVisible();
});
