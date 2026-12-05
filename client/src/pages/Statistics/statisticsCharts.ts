import { init, registerMap, use } from "echarts/core";
import { BarChart, EffectScatterChart, MapChart, ScatterChart, SunburstChart } from "echarts/charts";
import { GeoComponent, GridComponent, TooltipComponent, VisualMapComponent } from "echarts/components";
import { CanvasRenderer } from "echarts/renderers";

use([
  BarChart, EffectScatterChart, MapChart, ScatterChart, SunburstChart,
  GeoComponent, GridComponent, TooltipComponent, VisualMapComponent,
  CanvasRenderer,
]);

export type MapData = Parameters<typeof registerMap>[1];
export { init, registerMap };
