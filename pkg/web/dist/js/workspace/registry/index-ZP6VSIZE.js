var d={destroy:!0,responsive:!0,searching:!1,lengthMenu:[5,10,20,50,100],layout:{topStart:null,bottomStart:"pageLength",bottomEnd:"paging"}};function s(e,r,a){let l={...d,...a},t=e.querySelector(r);t&&(DataTable.ext.errMode="none",b(t),new DataTable(t,l))}function b(e){$(e).off("dt-error.dt").on("dt-error.dt",function(r,a,l,t){console.error("Datatable error: ",t);let n=a.nTable,c=$(n).find("thead tr th").length;requestAnimationFrame(()=>{let o=n.querySelector("tbody");o||(o=document.createElement("tbody"),n.appendChild(o)),o.innerHTML=`
        <tr class="text-center">
          <td colspan="${c}">An unexpected error occurred while loading the table data. Please refresh the page and try again. If the problem persists, please contact support.</td>
        </tr>  
        `})})}function i(e){s(e,"#llms-table",{columnDefs:[{width:"500px",targets:2}],order:[[3,"desc"]]})}htmx.onLoad(e=>{i(e)});
