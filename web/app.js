// catenary-sag 求解器控制台：所有数值都来自后端 /api/*，前端不重算。
"use strict";

const $ = (id) => document.getElementById(id);

const resultBox = $("result");
const errorBox = $("error");
const chartBox = $("chart");
const tensionBox = $("tensionResult");
const tableBox = $("tableResult");

// readParams 从表单读取参数对象。
function readParams() {
  return {
    span: Number($("span").value),
    tension: Number($("tension").value),
    weight: Number($("weight").value),
    height_diff: Number($("heightDiff").value),
  };
}

// showError 展示后端错误体（非法输入 / 不收敛都能看见）。
function showError(text) {
  errorBox.hidden = false;
  errorBox.textContent = text;
}

function clearError() {
  errorBox.hidden = true;
  errorBox.textContent = "";
}

// renderReport 渲染 /api/sag 返回的核算结果表。
function renderReport(r) {
  const rows = [
    ["弧垂（相对弦线最大落差）", r.sag.toFixed(4) + " m"],
    ["索长（双曲闭式解）", r.cable_length.toFixed(4) + " m"],
    ["最低点 x", r.low_point_x.toFixed(4) + " m"],
    ["最低点 y", r.low_point_y.toFixed(4) + " m"],
    ["c = H/w", r.catenary_parameter_c.toFixed(3) + " m"],
    ["弧垂/档距", r.sag_ratio.toFixed(4)],
    ["垂度区段", r.regime],
    ["抛物线近似弧垂", r.parabolic_sag.toFixed(4) + " m"],
    ["抛物线近似索长", r.parabolic_length.toFixed(4) + " m"],
  ];
  resultBox.innerHTML =
    "<table class=\"tbl\">" +
    rows
      .map(([k, v]) => "<tr><th>" + k + "</th><td>" + v + "</td></tr>")
      .join("") +
    "</table>";
  if (r.warning) {
    resultBox.innerHTML += "<p class=\"warn\">⚠ " + r.warning + "</p>";
  }
  resultBox.hidden = false;
}

// drawSVG 把后端 /api/profile 返回的采样点画成 SVG 曲线与弦线。
function drawSVG(profile) {
  const pts = profile.points;
  if (!pts || pts.length < 2) {
    showError("后端 profile 未返回采样点");
    return;
  }
  const W = 680, H = 360, pad = 36;
  let minX = pts[0].x, maxX = pts[pts.length - 1].x;
  let minY = Infinity, maxY = -Infinity;
  for (const p of pts) {
    if (p.y < minY) minY = p.y;
    if (p.y > maxY) maxY = p.y;
  }
  // 纵轴留出弦线端点，等比缩放，保持真实比例关系。
  const spanX = maxX - minX || 1;
  const spanY = maxY - minY || 1;
  const sx = (x) => pad + ((x - minX) / spanX) * (W - 2 * pad);
  const sy = (y) => H - pad - ((y - minY) / spanY) * (H - 2 * pad);

  const cable = pts.map((p) => sx(p.x).toFixed(1) + "," + sy(p.y).toFixed(1)).join(" ");
  const y0 = sy(pts[0].y);
  const y1 = sy(pts[pts.length - 1].y);
  const chord = sx(pts[0].x).toFixed(1) + "," + y0.toFixed(1) + " " +
    sx(pts[pts.length - 1].x).toFixed(1) + "," + y1.toFixed(1);

  chartBox.innerHTML =
    "<svg viewBox=\"0 0 " + W + " " + H + "\" class=\"svg\">" +
    "<polyline points=\"" + chord + "\" fill=\"none\" stroke=\"#999\" stroke-dasharray=\"4 3\"/>" +
    "<polyline points=\"" + cable + "\" fill=\"none\" stroke=\"#1a73e8\" stroke-width=\"2\"/>" +
    "<circle cx=\"" + sx(pts[0].x).toFixed(1) + "\" cy=\"" + y0.toFixed(1) +
      "\" r=\"4\" fill=\"#333\"/>" +
    "<circle cx=\"" + sx(pts[pts.length - 1].x).toFixed(1) + "\" cy=\"" + y1.toFixed(1) +
      "\" r=\"4\" fill=\"#333\"/>" +
    "</svg>" +
    "<p class=\"hint\">弧垂（最大落差）= " + profile.sag.toFixed(4) + " m，索长 = " +
      profile.cable_length.toFixed(4) + " m</p>";
  chartBox.hidden = false;
}

// apiPost 发送 JSON POST，返回解析后的 body 或抛出后端错误。
async function apiPost(path, payload) {
  const resp = await fetch(path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
  const data = await resp.json();
  if (!resp.ok || data.ok === false) {
    throw new Error("后端 " + path + " 返回 " + resp.status + "：" + (data.error || "未知错误"));
  }
  return data;
}

// loadExample 从后端取预置算例并填入表单。
async function loadExample() {
  clearError();
  try {
    const resp = await fetch("/api/example");
    const data = await resp.json();
    if (!resp.ok || data.error) {
      throw new Error("后端 /api/example 返回 " + resp.status + "：" + (data.error || "未知错误"));
    }
    $("span").value = data.span;
    $("tension").value = data.tension;
    $("weight").value = data.weight;
    $("heightDiff").value = data.height_diff || 0;
    resultBox.hidden = true;
    chartBox.hidden = true;
  } catch (err) {
    showError(String(err.message || err));
  }
}

// computeSag 调 /api/sag 渲染结果表。
async function computeSag() {
  clearError();
  try {
    const data = await apiPost("/api/sag", readParams());
    renderReport(data.result);
  } catch (err) {
    showError(String(err.message || err));
  }
}

// drawProfile 调 /api/profile 绘制曲线。
async function drawProfile() {
  clearError();
  try {
    const payload = readParams();
    payload.points = 101;
    const data = await apiPost("/api/profile", payload);
    drawSVG(data.profile);
  } catch (err) {
    showError(String(err.message || err));
  }
}

// solveTension 调 /api/tension 反解张力。
async function solveTension() {
  clearError();
  tensionBox.hidden = true;
  const payload = {
    span: Number($("span").value),
    weight: Number($("weight").value),
    height_diff: Number($("heightDiff").value),
    target_length: Number($("targetLength").value),
    max_iterations: Number($("maxIter").value),
  };
  if ($("alpha").value !== "") payload.alpha = Number($("alpha").value);
  if ($("dt").value !== "") payload.dt_degC = Number($("dt").value);
  try {
    const data = await apiPost("/api/tension", payload);
    const s = data.solution;
    let html =
      "<table class=\"tbl\">" +
      "<tr><th>反解水平张力 H</th><td>" + s.tension.toFixed(2) + " N</td></tr>" +
      "<tr><th>迭代次数 / 收敛</th><td>" + s.iterations + " / " + (s.converged ? "是" : "否") + "</td></tr>" +
      "<tr><th>相对残差</th><td>" + s.relative_residual.toExponential(2) + "</td></tr>" +
      "<tr><th>对应弧垂</th><td>" + s.result.sag.toFixed(4) + " m</td></tr>" +
      "<tr><th>对应索长</th><td>" + s.result.cable_length.toFixed(4) + " m</td></tr>" +
      "</table>";
    if (data.thermal) {
      html += "<p class=\"hint\">温度伸长：α=" + data.thermal.alpha + "，Δt=" +
        data.thermal.dt_degC + " °C → 索长 " + data.thermal.length_at_temp.toFixed(4) + " m</p>";
    }
    tensionBox.innerHTML = html;
    tensionBox.hidden = false;
  } catch (err) {
    showError(String(err.message || err));
  }
}

// runTable 调 /api/table 渲染张力扫描表。
async function runTable() {
  clearError();
  tableBox.hidden = true;
  const payload = {
    span: Number($("span").value),
    weight: Number($("weight").value),
    height_diff: Number($("heightDiff").value),
    h_min: Number($("hMin").value),
    h_max: Number($("hMax").value),
    steps: Number($("steps").value),
  };
  try {
    const data = await apiPost("/api/table", payload);
    const rows = data.table.rows
      .map((r) =>
        "<tr><td>" + r.tension.toFixed(1) + "</td><td>" + r.sag.toFixed(4) +
        "</td><td>" + r.cable_length.toFixed(4) + "</td><td>" +
        r.low_point_x.toFixed(2) + "</td><td>" + r.regime + "</td></tr>")
      .join("");
    tableBox.innerHTML =
      "<table class=\"tbl\"><tr><th>H (N)</th><th>弧垂 (m)</th><th>索长 (m)</th>" +
      "<th>最低点 x (m)</th><th>区段</th></tr>" + rows + "</table>";
    tableBox.hidden = false;
  } catch (err) {
    showError(String(err.message || err));
  }
}

$("loadExample").addEventListener("click", loadExample);
$("computeSag").addEventListener("click", computeSag);
$("drawProfile").addEventListener("click", drawProfile);
$("solveTension").addEventListener("click", solveTension);
$("runTable").addEventListener("click", runTable);

// 页面打开时先加载示例。
loadExample();
