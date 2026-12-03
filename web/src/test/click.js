import { fireEvent } from "@testing-library/react";

// click fires a synchronous click (no extra dependency such as user-event).
export default function click(element) {
  fireEvent.click(element);
}
