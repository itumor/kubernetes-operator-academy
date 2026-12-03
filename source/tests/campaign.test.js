import test from 'node:test';import assert from 'node:assert/strict';import {Engine} from '../js/engine.js';import {lessons} from '../data/curriculum.js';
const p={codes:[0],incidents:[0],arch:[0,1]};
const run=[
 e=>{e.patch(5);e.drain();e.drift();e.drain()},
 e=>{e.delete();e.crd=false;e.install();e.create(20);e.create(3);e.drain()},
 e=>{e.lag=5;e.patch(5);e.drain()},
 e=>{e.idempotent=false;e.enqueue();e.drain();e.fixDuplicates();e.setFault('429');e.drain(20);e.setFault('none');e.drain()},
 e=>{e.drift('deployment');e.drain()},
 e=>{e.setCloud();e.drain();e.setFault('cloud');e.delete();e.drain(20);e.setFault('none');e.drain()},
 e=>{e.statusBug=true;e.patch(5);e.statusBug=false;e.evidence.statusFixed=true;e.enqueue();e.drain()},
 e=>{e.setFault('429');e.enqueue();e.drain(20);e.lag=3;e.setFault('none');e.drain()},
 e=>{e.admission=false;e.patch(5);e.admission=true;e.version='v1beta1';e.cr.apiVersion='academy.example/v1beta1';e.evidence.migrated=true},
 e=>{e.setCloud();e.drain();e.setFault('cloud');e.enqueue();e.drain(20);e.setFault('none');e.drain()},
 e=>{e.permitted=false;e.patch(5);e.drain(20);e.permitted=true;e.enqueue();e.drain()},
 e=>{}
];
for(let i=0;i<lessons.length;i++)test('Mission '+(i+1)+' objective reachable',()=>{let e=new Engine();run[i](e);assert.ok(lessons[i].check(e,p),lessons[i].task)});
