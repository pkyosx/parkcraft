import React from "react";
import {createRoot} from "react-dom/client";
import {GridPage} from "./page";

createRoot(document.getElementById("grid")!).render(<GridPage />);
