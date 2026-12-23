import React from "react";
import {createRoot} from "react-dom/client";
import {World} from "./world";

createRoot(document.getElementById("world")!).render(<World />);
