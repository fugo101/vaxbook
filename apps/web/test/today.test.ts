import { afterEach, describe, expect, test, vi } from "vitest";
import { todayInVietnam } from "../src/today";

describe("today in Vietnam", () => {
  const deviceTimeZone = process.env.TZ;
  afterEach(() => {
    if (deviceTimeZone === undefined) delete process.env.TZ;
    else process.env.TZ = deviceTimeZone;
  });

  // Midnight in Vietnam is 17:00 UTC. The hour shows that the device's zone is set.
  test.each([
    ["America/Los_Angeles", 8],
    ["UTC", 16],
    ["Asia/Ho_Chi_Minh", 23],
    ["Pacific/Kiritimati", 6],
  ])("changes at midnight in Vietnam on a device in %s", (timeZone, hour) => {
    process.env.TZ = timeZone;
    const before = new Date("2026-02-28T16:59:59.999Z");
    expect(before.getHours()).toBe(hour);
    expect(todayInVietnam(before)).toBe("2026-02-28");
    expect(todayInVietnam(new Date("2026-02-28T17:00:00Z"))).toBe("2026-03-01");
    expect(todayInVietnam(new Date("2026-12-31T17:00:00Z"))).toBe("2027-01-01");
  });

  test("reads the clock by default", () => {
    vi.useFakeTimers({ now: new Date("2026-02-28T17:00:00Z") });
    expect(todayInVietnam()).toBe("2026-03-01");
    vi.useRealTimers();
  });
});
