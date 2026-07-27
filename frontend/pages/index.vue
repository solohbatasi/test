<script setup lang="ts">
import { ArrowDown, Check, CircleDollarSign, PlugZap, ShieldCheck, TicketCheck, TrendingUp } from '@lucide/vue'
import { toContentSlug } from '~/utils/content'

const title='Kadi Labs | Software Engineering and Digital Innovation'
const description='Kadi Labs builds secure, scalable software platforms for payments, public services, business operations and digital experiences across Africa.'
const { error: settingsError }=usePublicSite()
const services=[
  ['01','Custom Software Engineering','Purpose-built platforms shaped around complex workflows and long-term operational needs.','/services/custom-software-engineering'],
  ['02','Enterprise Systems','Dependable systems that connect departments, data, people and critical business processes.','/services/enterprise-systems'],
  ['03','Digital Payments','Secure payment architecture, collection workflows, reconciliation and M-Pesa integration.','/services/digital-payments'],
  ['04','Cloud and DevOps','Practical infrastructure, delivery automation and production operations for resilient software.','/services/cloud-and-devops'],
  ['05','API Integrations','Well-designed interfaces that help platforms exchange data and operate as one ecosystem.','/services/api-integrations'],
  ['06','Data and Analytics','Reporting and decision-support capabilities built into the systems where work happens.','/services/data-and-analytics']
]
const industries=['Government and Public Services','Events and Entertainment','Utilities and Revenue Management','Education','Mobility and Smart Cities','Enterprise Operations']
const principles=[
  ['Built for Production','We engineer for real operating conditions: reliability, maintainability, observability and clear ownership after launch.'],
  ['Secure by Design','Security is part of architecture, access control, data handling and delivery—not a review deferred until the end.'],
  ['Integration Ready','Our systems are designed to work with payment networks, existing platforms, public APIs and evolving infrastructure.'],
  ['Designed to Scale','We establish sound boundaries and efficient foundations so products can grow without needless early complexity.']
]
const technologies=['Go','Gin','Vue','Nuxt','PostgreSQL','REST APIs','M-Pesa Daraja','Docker','Linux','Nginx','Cloud infrastructure','CI/CD']
</script>

<template>
  <div>
    <SeoMetadata :title="title" :description="description"/>
    <section class="overflow-hidden border-b border-line">
      <AppContainer>
        <div class="grid min-h-[calc(100svh-5rem)] gap-14 py-16 lg:grid-cols-[1.05fr_.95fr] lg:items-center lg:py-20">
          <div class="max-w-4xl">
            <p class="type-eyebrow text-brand-blue">Software engineering for real-world impact</p>
            <h1 class="type-display mt-6 max-w-4xl text-deep-navy">Digital systems built to move organizations forward.</h1>
            <p class="type-body-lg mt-8 max-w-2xl text-muted">Kadi Labs designs secure, scalable software platforms for payments, public services, business operations and connected digital experiences across Africa.</p>
            <div class="mt-10 flex flex-wrap gap-3"><AppButton to="/case-studies">Explore Our Work</AppButton><AppButton to="/contact" variant="secondary">Start a Project</AppButton></div>
            <a href="#capabilities" class="mt-14 inline-flex items-center gap-2 text-sm font-medium text-muted hover:text-brand-blue"><ArrowDown :size="17" aria-hidden="true"/>Explore our capabilities</a>
          </div>
          <div class="relative mx-auto w-full max-w-2xl" aria-label="Abstract representation of connected digital operations">
            <div class="absolute -inset-y-8 left-1/2 w-screen -translate-x-1/2 bg-soft lg:left-16 lg:translate-x-0"></div>
            <div class="relative border border-line bg-white p-5 sm:p-7">
              <div class="flex items-center justify-between border-b border-line pb-5"><div><p class="type-eyebrow text-muted">Connected operations</p><p class="mt-2 font-semibold text-deep-navy">System overview</p></div><span class="inline-flex items-center gap-2 text-sm font-medium text-success"><span class="size-2 rounded-full bg-brand-green"></span>Operational</span></div>
              <div class="grid gap-px bg-line sm:grid-cols-2">
                <div class="bg-white py-6 sm:pr-6"><CircleDollarSign class="text-brand-blue" :size="24" aria-hidden="true"/><p class="mt-8 text-sm text-muted">Transaction flow</p><p class="mt-1 text-xl font-semibold text-deep-navy">Validated</p></div>
                <div class="bg-white py-6 sm:pl-6"><TicketCheck class="text-brand-green" :size="24" aria-hidden="true"/><p class="mt-8 text-sm text-muted">Event operations</p><p class="mt-1 text-xl font-semibold text-deep-navy">Connected</p></div>
                <div class="bg-white py-6 sm:pr-6"><TrendingUp class="text-brand-blue" :size="24" aria-hidden="true"/><p class="mt-8 text-sm text-muted">Revenue reporting</p><div class="mt-3 flex h-9 items-end gap-1" aria-hidden="true"><span v-for="height in [35,55,43,70,62,88]" :key="height" class="w-full bg-blue-100" :style="{height:`${height}%`}"></span></div></div>
                <div class="bg-white py-6 sm:pl-6"><PlugZap class="text-brand-green" :size="24" aria-hidden="true"/><p class="mt-8 text-sm text-muted">API integration</p><div class="mt-4 flex items-center gap-2" aria-hidden="true"><span class="size-3 rounded-full bg-brand-blue"></span><span class="h-px flex-1 bg-line"></span><span class="size-3 rounded-full bg-brand-green"></span><span class="h-px flex-1 bg-line"></span><Check :size="16" class="text-success"/></div></div>
              </div>
              <div class="mt-5 flex items-center gap-3 bg-soft p-4"><ShieldCheck :size="20" class="text-brand-blue" aria-hidden="true"/><p class="text-sm text-muted">Secure interfaces · clear system boundaries · production visibility</p></div>
            </div>
          </div>
        </div>
      </AppContainer>
    </section>

    <section id="capabilities" class="section-space"><AppContainer><div class="grid gap-12 lg:grid-cols-[.8fr_1.2fr]"><p class="type-eyebrow text-brand-blue">How we work</p><div><h2 class="type-h2 max-w-3xl text-deep-navy">Technology should solve real problems.</h2><p class="type-body-lg mt-7 max-w-3xl text-muted">Kadi Labs combines product thinking, software engineering, systems integration, deployment and production support to turn difficult operational challenges into dependable digital products.</p><div class="mt-10 flex flex-wrap gap-x-8 gap-y-4 text-sm font-semibold text-deep-navy"><span v-for="item in ['Product thinking','Software engineering','Systems integration','Deployment','Production support']" :key="item" class="inline-flex items-center gap-2"><Check :size="16" class="text-brand-green" aria-hidden="true"/>{{item}}</span></div></div></div></AppContainer></section>

    <section class="section-space bg-soft"><AppContainer><SectionHeader eyebrow="Selected products" title="Products built around real operations." description="Focused platforms created to simplify transactions, participation and digital service delivery."/><div class="mt-16 grid gap-x-12 gap-y-12 md:grid-cols-2"><ProductCard name="PulseTik Africa" primary to="/products/pulsetik-africa" external="https://pulsetikafrica.com" description="An audience-engagement platform for event discovery, ticketing, digital voting, contests, nominee management, payment collection, organizer operations and transaction reporting."/><ProductCard name="Kadi Developer Payment Gateway" to="/products/kadi-developer-payment-gateway" description="Developer-focused payment infrastructure for integrating collection workflows into digital products. Product details will be published as they are approved."/></div></AppContainer></section>

    <section class="section-space"><AppContainer><SectionHeader eyebrow="Core services" title="Engineering capability across the product lifecycle."/><div class="mt-16"><ServicePreview v-for="service in services" :key="service[0]" :number="service[0]" :title="service[1]" :description="service[2]" :to="service[3]"/></div></AppContainer></section>

    <section class="section-space bg-deep-navy text-white"><AppContainer><div class="grid gap-10 lg:grid-cols-[.75fr_1.25fr]"><div><p class="type-eyebrow text-blue-200">Selected experience</p><p class="type-small mt-5 max-w-xs text-blue-100">Selected delivery experience from the Kadi Labs engineering team.</p></div><div class="grid gap-px bg-white/20 sm:grid-cols-2"><div v-for="item in ['Events, ticketing and digital voting','Water billing and revenue management','Early-warning and incident-response systems','Smart parking and municipal revenue']" :key="item" class="min-h-44 bg-deep-navy p-6 sm:p-8"><h2 class="type-h3">{{item}}</h2></div></div></div></AppContainer></section>

    <section class="section-space"><AppContainer><div class="grid gap-14 lg:grid-cols-[.8fr_1.2fr]"><SectionHeader eyebrow="Industries" title="Digital infrastructure for complex environments." description="We bring relevant engineering experience while learning the operational realities of every organization."/><div class="grid sm:grid-cols-2 sm:gap-x-10"><IndustryLink v-for="industry in industries" :key="industry" :label="industry" :to="`/industries/${toContentSlug(industry)}`"/></div></div></AppContainer></section>

    <section class="section-space border-y border-line bg-soft"><AppContainer><SectionHeader eyebrow="Engineering principles" title="The standards behind the work."/><div class="mt-16 grid gap-x-10 gap-y-12 md:grid-cols-2 lg:grid-cols-4"><article v-for="(principle,index) in principles" :key="principle[0]" class="border-t border-deep-navy pt-6"><span class="type-small text-muted">0{{index+1}}</span><h3 class="type-h3 mt-5 text-deep-navy">{{principle[0]}}</h3><p class="type-body mt-4 text-muted">{{principle[1]}}</p></article></div></AppContainer></section>

    <section class="section-space"><AppContainer><div class="grid gap-12 lg:grid-cols-[1fr_1fr]"><SectionHeader eyebrow="Technology ecosystem" title="Built for modern technology ecosystems." description="We choose proven tools according to the product, integration and operating environment—not fashion."/><ul class="grid grid-cols-2 border-t border-line sm:grid-cols-3" aria-label="Technology capabilities"><li v-for="technology in technologies" :key="technology" class="border-b border-line py-4 text-sm font-semibold text-deep-navy">{{technology}}</li></ul></div></AppContainer></section>

    <CTASection title="Let’s build something that matters." description="Bring us the challenge, workflow or idea. We will help shape it into a dependable digital product."><AppButton to="/contact" variant="light">Start a Project</AppButton><AppButton to="/services" variant="secondary" class="border-white/40 bg-transparent text-white hover:bg-white hover:text-deep-navy">Explore Our Capabilities</AppButton></CTASection>
    <p v-if="settingsError" class="sr-only">Live site settings are temporarily unavailable; approved default content is displayed.</p>
  </div>
</template>
