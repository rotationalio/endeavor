var d={destroy:!0,responsive:!0,searching:!1,lengthMenu:[5,10,20,50,100],layout:{topStart:null,bottomStart:"pageLength",bottomEnd:"paging"}};function s(t,r,o){let l={...d,...o},e=t.querySelector(r);e&&(DataTable.ext.errMode="none",b(e),new DataTable(e,l))}function b(t){$(t).off("dt-error.dt").on("dt-error.dt",function(r,o,l,e){console.error("Datatable error: ",e);let n=o.nTable,c=$(n).find("thead tr th").length;requestAnimationFrame(()=>{let a=n.querySelector("tbody");a||(a=document.createElement("tbody"),n.appendChild(a)),a.innerHTML=`
        <tr class="text-center">
          <td colspan="${c}">An unexpected error occurred while loading the table data. Please refresh the page and try again. If the problem persists, please contact support.</td>
        </tr>  
        `})})}function i(t){s(t,"#tools-table",{order:[[5,"desc"]]})}htmx.onLoad(t=>{i(t)});
