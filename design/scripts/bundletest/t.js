const React=require('react'),S=require('react-dom/server'),fs=require('fs'),path=require('path');
global.window={React};global.React=React;
const dir=path.join(__dirname,'..','..','system','project','components');
eval(fs.readFileSync(path.join(dir,'bundle.js'),'utf8'));
const A=window.AtelierPaper;let bad=0;
for(const n of fs.readdirSync(dir)){const f=path.join(dir,n,'preview.html');if(!fs.existsSync(f)||n==='Cover')continue;
 const src=fs.readFileSync(f,'utf8');const m=/<script>\n([\s\S]*?)<\/script>/.exec(src);
 let el=null;const ReactDOM={createRoot:()=>({render:e=>{el=e}})};const document={getElementById:()=>({})};
 try{new Function('window','React','ReactDOM','document',m[1])(window,React,ReactDOM,document);const out=S.renderToStaticMarkup(el);if(!A[n])throw new Error('no export');console.log('ok',n,out.length);}catch(e){bad++;console.log('FAIL',n,e.message)}}
const want=86;if(Object.keys(A).length!==want){bad++;console.log('FAIL exports: want',want)}
console.log('exports',Object.keys(A).length,'bad',bad);process.exitCode=bad?1:0;
