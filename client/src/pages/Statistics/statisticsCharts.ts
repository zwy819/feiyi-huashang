import { init, registerMap, use } from "echarts/core";
import { BarChart, EffectScatterChart, MapChart, PieChart, ScatterChart, SunburstChart } from "echarts/charts";
import { GeoComponent, GridComponent, LegendComponent, TooltipComponent, VisualMapComponent } from "echarts/components";
import { CanvasRenderer } from "echarts/renderers";

use([
  BarChart, EffectScatterChart, MapChart, PieChart, ScatterChart, SunburstChart,
  GeoComponent, GridComponent, LegendComponent, TooltipComponent, VisualMapComponent,
  CanvasRenderer,
]);

export type MapData = Parameters<typeof registerMap>[1];
export { init, registerMap };
