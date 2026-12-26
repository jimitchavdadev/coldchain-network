import { test, expect } from '@playwright/test';

test('ColdChain Network loads custody ledger, validates, filters, and persists handover', async ({ page }) => {
  const consoleErrors: string[] = [];
  page.on('console', (msg) => { if (msg.type() === 'error') consoleErrors.push(msg.text()); });
  page.on('pageerror', (err) => consoleErrors.push(err.message));

  await page.setViewportSize({ width: 1280, height: 800 });
  await page.goto('/');
  await expect(page.getByRole('heading', { name: 'ColdChain Network' })).toBeVisible();
  await expect(page.getByText('Custody Ledger & Handovers')).toBeVisible();

  const code = `SHP-E2E-${Date.now()}`;
  await page.getByLabel('Shipment Code').fill(code);
  await page.getByLabel('Receiving Party').fill('Basel BioHub');
  await page.getByLabel('Hub Location').fill('Zurich Terminal');
  await page.getByLabel('Temperature C').fill('11.4');
  await page.getByLabel('Signature Hash').fill('');
  await page.getByRole('button', { name: 'Record Handover' }).click();
  await expect(page.getByRole('status')).toContainText(`Handover signed for ${code} (Excursion: true)`);

  await page.reload();
  await expect(page.getByText(code).first()).toBeVisible();

  await page.getByLabel('Filter Shipment').fill(code);
  await page.getByRole('button', { name: 'Filter' }).click();
  await expect(page.locator('tbody tr')).toHaveCount(1);
  await page.screenshot({ path: '../test-results/coldchain-desktop.png', fullPage: true });

  await page.setViewportSize({ width: 390, height: 844 });
  await page.screenshot({ path: '../test-results/coldchain-mobile.png', fullPage: true });
  expect(consoleErrors).toEqual([]);
});
