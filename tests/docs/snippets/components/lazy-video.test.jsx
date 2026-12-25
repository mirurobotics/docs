import { render } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { LazyVideo } from "../../../../docs/snippets/components/lazy-video.jsx";

function stubObserver() {
  const observer = { observe: vi.fn(), disconnect: vi.fn() };
  vi.stubGlobal("IntersectionObserver", function (callback) {
    observer.notify = (isIntersecting) => callback([{ isIntersecting }]);
    return observer;
  });
  return observer;
}

function renderVideo(props) {
  const observer = stubObserver();
  const { container, unmount } = render(<LazyVideo {...props} />);
  return { observer, unmount, video: container.querySelector("video") };
}

describe("LazyVideo", () => {
  it("should play only while on screen", () => {
    const { observer, video } = renderVideo();
    expect(observer.observe).toHaveBeenCalledWith(video);
    expect(video.paused).toBe(true);

    observer.notify(true);
    expect(video.paused).toBe(false);

    observer.notify(false);
    expect(video.paused).toBe(true);
  });

  it("should ignore a browser that blocks playback", async () => {
    const { observer, video } = renderVideo();
    video.play = vi.fn().mockRejectedValue(new DOMException("blocked"));
    observer.notify(true);
    await expect(video.play.mock.results[0].value).rejects.toThrow();
    expect(video.paused).toBe(true);
  });

  it("should stop observing when removed", () => {
    const { observer, unmount } = renderVideo();
    unmount();
    expect(observer.disconnect).toHaveBeenCalledOnce();
  });

  it("should style the video", () => {
    const { video } = renderVideo({ className: "a", aspectRatio: "16 / 9" });
    expect(video.className).toBe("w-full a");
    expect(video.style.aspectRatio).toBe("16 / 9");
  });
});
