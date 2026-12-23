import { expect, test, type Page } from '@playwright/test'

const username = process.env.PG_E2E_USER || 'admin'
const password = process.env.PG_E2E_PASSWORD || ''

async function login(page: Page) {
  await page.goto('/login')
  await page.getByLabel('用户名').fill(username)
  await page.getByLabel('密码').fill(password)
  await page.getByRole('button', { name: '登录' }).click()
  await expect(page).toHaveURL(/\/dashboard/, { timeout: 15_000 })
}

test.describe('UI preferences', () => {
  test.beforeEach(async ({ page }) => {
    await login(page)
    await page.waitForTimeout(400)
  })

  test('defaults to light and manual refresh', async ({ page }) => {
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'light')
    await expect(page.locator('html')).toHaveAttribute('lang', 'zh-CN')
    await expect(page.locator('.refresh-mode')).toContainText('手动刷新')
    expect(await page.evaluate(() => localStorage.getItem('pg.dashboard.refreshMode'))).toBeNull()
  })

  test('collapsed sidebar icons align and persist', async ({ page }) => {
    await page.locator('.sidebar-toggle').click()
    await page.waitForTimeout(300)
    const centers = await page.evaluate(() => {
      const center = (el: Element) => {
        const r = el.getBoundingClientRect()
        return Math.round(r.left + r.width / 2)
      }
      return {
        toggle: center(document.querySelector('.sidebar-toggle .el-icon')!),
        menu: [...document.querySelectorAll('.sidebar .el-menu-item .el-icon')].map(center),
      }
    })
    expect(centers.menu.length).toBeGreaterThan(0)
    for (const x of centers.menu) expect(Math.abs(x - centers.toggle)).toBeLessThanOrEqual(1)
    await page.reload({ waitUntil: 'networkidle' })
    await page.waitForTimeout(300)
    expect(await page.locator('.sidebar').evaluate((el) => Math.round(el.getBoundingClientRect().width))).toBe(64)
  })

  test('language and theme switch and persist', async ({ page }) => {
    await page.locator('.locale-button').click()
    await page.locator('.el-dropdown-menu__item').filter({ hasText: 'English' }).last().click()
    await expect(page.locator('html')).toHaveAttribute('lang', 'en-US')
    await expect(page.locator('.header-title')).toHaveText('Dashboard')
    await page.reload({ waitUntil: 'networkidle' })
    await expect(page.locator('.header-title')).toHaveText('Dashboard')

    await page.locator('.preference-controls .header-icon-button').click()
    await page.locator('.el-dropdown-menu__item').filter({ hasText: 'Dark' }).last().click()
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
    await page.reload({ waitUntil: 'networkidle' })
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')

    await page.locator('.preference-controls .header-icon-button').click()
    await page.locator('.el-dropdown-menu__item').filter({ hasText: 'System' }).last().click()
    await page.emulateMedia({ colorScheme: 'dark' })
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
    await page.emulateMedia({ colorScheme: 'light' })
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'light')
  })

  test('refresh interval selection persists and manual mode stops requesting', async ({ page }) => {
    test.setTimeout(60_000)
    let overviewRequests = 0
    page.on('request', (req) => {
      if (req.url().includes('/dashboard/overview')) overviewRequests++
    })
    await page.locator('.refresh-mode .el-select').click()
    await page.locator('.el-select-dropdown__item').filter({ hasText: '5 秒' }).last().click()
    expect(await page.evaluate(() => localStorage.getItem('pg.dashboard.refreshMode'))).toBe('5')
    await page.waitForTimeout(500)
    const before = overviewRequests
    await page.waitForTimeout(5_500)
    expect(overviewRequests - before).toBeGreaterThanOrEqual(1)

    await page.locator('.refresh-mode .el-select').click()
    await page.locator('.el-select-dropdown__item').filter({ hasText: '手动刷新' }).last().click()
    expect(await page.evaluate(() => localStorage.getItem('pg.dashboard.refreshMode'))).toBe('manual')
    await page.waitForTimeout(500)
    const manualBefore = overviewRequests
    await page.waitForTimeout(5_500)
    expect(overviewRequests - manualBefore).toBe(0)
  })
})
