import React, {useMemo, useRef} from 'react';
import {createRoot} from 'react-dom/client';
import {ConfigProvider, Select, Checkbox, Popover, Button} from 'antd';
import {AgGridReact, useGridFilter} from 'ag-grid-react';
import {ModuleRegistry, InfiniteRowModelModule, TextFilterModule, NumberFilterModule, DateFilterModule, CustomFilterModule, LocaleModule, ValidationModule} from 'ag-grid-community';
ModuleRegistry.registerModules([InfiniteRowModelModule, TextFilterModule, NumberFilterModule, DateFilterModule, CustomFilterModule, LocaleModule, ValidationModule]);

// Máy chủ giả lập: 100.000 hồ sơ, lọc và sắp xếp phía máy chủ, bỏ dấu tiếng Việt như immutable_unaccent ở CSDL
const TT = ['Nháp','Đang duyệt','Đã duyệt','Đã phát hành'];
const LOAI = ['Bản vẽ kết cấu','Bản vẽ kiến trúc','Biên bản nghiệm thu','Hợp đồng','Thuyết minh'];
const rows = Array.from({length:100000},(_,i)=>({ma:`HS-${String(i+1).padStart(6,'0')}`,ten:`${LOAI[i%5]} tầng ${i%40+1}`,tt:TT[i%4],pb:i%9+1,ngay:new Date(Date.UTC(2026,0,1+i%360)).toISOString().slice(0,10)}));
const bd = s=>s.normalize('NFD').replace(/[\u0300-\u036f]/g,'').replace(/đ/g,'d').replace(/Đ/g,'D').toLowerCase();
window.goi=[];
function dieuKien(f,v){
  if(f.conditions) return f.operator==='AND'?f.conditions.every(c=>dieuKien(c,v)):f.conditions.some(c=>dieuKien(c,v));
  if(f.filterType==='tap') return f.values.includes(v);
  if(f.filterType==='text') return f.type==='contains'?bd(v).includes(bd(f.filter)):f.type==='startsWith'?bd(v).startsWith(bd(f.filter)):bd(v)===bd(f.filter);
  if(f.filterType==='number') return f.type==='greaterThan'?v>f.filter:f.type==='lessThan'?v<f.filter:v===f.filter;
  if(f.filterType==='date') return f.type==='inRange'?v>=f.dateFrom.slice(0,10)&&v<=f.dateTo.slice(0,10):f.type==='greaterThan'?v>f.dateFrom.slice(0,10):v===f.dateFrom.slice(0,10);
}
const nguon={getRows(p){
  window.goi.push(JSON.parse(JSON.stringify({startRow:p.startRow,endRow:p.endRow,filterModel:p.filterModel,sortModel:p.sortModel})));
  setTimeout(()=>{
    let r=rows; for(const [k,f] of Object.entries(p.filterModel||{})) r=r.filter(x=>dieuKien(f,x[k]));
    for(const s of [...p.sortModel].reverse()) r=[...r].sort((a,b)=>(a[s.colId]<b[s.colId]?-1:a[s.colId]>b[s.colId]?1:0)*(s.sort==='asc'?1:-1));
    window.tong=r.length; p.successCallback(r.slice(p.startRow,p.endRow),r.length);
  },30);
}};
function LocTap({model,onModelChange,values}){
  useGridFilter({doesFilterPass:()=>true});
  return <div style={{padding:12}}><Checkbox.Group style={{display:'grid',gap:8}} options={values} value={model?.values||[]} onChange={v=>onModelChange(v.length?{filterType:'tap',values:v}:null)}/></div>;
}
function LocTapNoi({model,onModelChange,values}){
  return <Select data-testid="tt" mode="multiple" size="small" allowClear maxTagCount="responsive" placeholder="Tất cả" style={{width:'100%'}} options={values.map(v=>({value:v,label:v}))} value={model?.values||[]} onChange={v=>onModelChange(v.length?{filterType:'tap',values:v}:null)}/>;
}
const vi={contains:'Chứa',equals:'Bằng',startsWith:'Bắt đầu bằng',greaterThan:'Lớn hơn',lessThan:'Nhỏ hơn',inRange:'Trong khoảng',filterOoo:'Lọc...',loadingOoo:'Đang tải...',noRowsToShow:'Không có dữ liệu',andCondition:'VÀ',orCondition:'HOẶC'};
function App(){
  const cot=useMemo(()=>[
    {field:'ma',headerName:'Mã hồ sơ',filter:'agTextColumnFilter',width:150},
    {field:'ten',headerName:'Tên hồ sơ',filter:'agTextColumnFilter',flex:1,minWidth:220},
    {field:'tt',headerName:'Trạng thái',width:200,filter:{component:LocTap},filterParams:{values:TT},floatingFilterComponent:LocTapNoi,floatingFilterComponentParams:{values:TT}},
    {field:'pb',headerName:'Phiên bản',filter:'agNumberColumnFilter',width:130},
    {field:'ngay',headerName:'Ngày cập nhật',filter:'agDateColumnFilter',width:190},
  ],[]);
  return <ConfigProvider theme={{token:{colorPrimary:'#0066b3'}}}><div style={{height:560,padding:16}}>
    <AgGridReact enableFilterHandlers columnDefs={cot} defaultColDef={{floatingFilter:true,sortable:true,resizable:true,filterParams:{debounceMs:200}}} rowModelType="infinite" cacheBlockSize={100} datasource={nguon} localeText={vi} onGridReady={e=>{window.api=e.api}}/>
  </div></ConfigProvider>;
}
createRoot(document.getElementById('r')).render(<App/>);
