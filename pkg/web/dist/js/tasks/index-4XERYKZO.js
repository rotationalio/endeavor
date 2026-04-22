var d={destroy:!0,responsive:!0,searching:!1,lengthMenu:[5,10,20,50,100],layout:{topStart:null,bottomStart:"pageLength",bottomEnd:"paging"}};function l(t,r,a){let s={...d,...a},e=t.querySelector(r);e&&(DataTable.ext.errMode="none",b(e),new DataTable(e,s))}function b(t){$(t).off("dt-error.dt").on("dt-error.dt",function(r,a,s,e){console.error("Datatable error: ",e);let n=a.nTable,c=$(n).find("thead tr th").length;requestAnimationFrame(()=>{let o=n.querySelector("tbody");o||(o=document.createElement("tbody"),n.appendChild(o)),o.innerHTML=`
        <tr class="text-center">
          <td colspan="${c}">An unexpected error occurred while loading the table data. Please refresh the page and try again. If the problem persists, please contact support.</td>
        </tr>  
        `})})}function i(t){l(t,"#tasks-table",{columnDefs:[{width:"450px",targets:1}],order:[[5,"desc"]]})}htmx.onLoad(t=>{i(t)});
