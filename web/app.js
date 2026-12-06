
const form = document.querySelector("#form");
const urlInput = document.querySelector("#urlInput");
const checkBtn = document.querySelector("#checkBtn");
const msg = document.querySelector("#msg");
const resSection = document.querySelector("#result");
const resUrl = document.querySelector("#resultUrl");
const resStatus = document.querySelector("#resultStatus");
const resTime = document.querySelector("#resultTime");

form.addEventListener("submit",async (e) =>{
    e.preventDefault();

    msg.textContent="checking website..."
    resSection.hidden = true
    checkBtn.disabled = true

    try{
        const response = await fetch("/api/check",{
            method:"POST",
            headers:{
            "Content-Type":"application/json"
            },
            body:JSON.stringify({
                url:urlInput.value
            }),
        });

        const data = await response.json();
        
        if(!response.ok){
            throw new Error(data.error || "the check failed");            
        }
        
        resUrl.textContent = `website:${data.url}`
        resStatus.textContent = `status:${data.status}`
        resTime.textContent = `response time:${data.responseTimeMs.toFixed(2)}ms`


        resSection.hidden = false
        msg.textContent = "check complete"
    }catch(error){
        msg.textContent = error.message
    }finally{
        checkBtn.disabled = false
    }
})






