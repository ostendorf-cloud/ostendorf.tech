<!-- Content, all rights reserved. See NOTICE. -->
<script setup lang="ts">
// The sections of the privacy policy that only this site has, after the shared blocks of the ui
// library. The German text is the binding one.
defineProps<{ locale: string }>()
</script>

<template>
  <div v-if="locale.startsWith('de')" lang="de-DE" class="flex flex-col gap-8">
    <section id="contact-form" class="flex flex-col gap-3">
      <h2 class="text-xl font-semibold">Kontaktformular</h2>
      <p>
        Wenn Sie das Kontaktformular absenden, übermittelt Ihr Browser Ihren Namen, Ihre
        E-Mail-Adresse und Ihre Nachricht an unseren Server. Unser Server schickt uns diese Angaben
        als E-Mail. Die Website selbst speichert sie nicht. Für die weitere Verarbeitung gilt der
        Abschnitt „Anfrage per E-Mail oder Telefon“.
      </p>
      <p>
        Unser Server begrenzt, wie viele Anfragen in kurzer Zeit von einer IP-Adresse kommen dürfen.
        Dafür hält er Ihre IP-Adresse vorübergehend im Arbeitsspeicher und schreibt sie dabei nicht
        auf einen Datenträger. Außerdem löst Ihr Browser vor dem Absenden eine Rechenaufgabe, die
        unser Server stellt. Ein anderer Dienst ist am Spamschutz nicht beteiligt. Grundlage ist
        Art. 6 Abs. 1 lit. f DSGVO. Wir haben ein berechtigtes Interesse daran, das Formular vor
        Missbrauch zu schützen.
      </p>
    </section>
    <section id="instagram-posts" class="flex flex-col gap-3">
      <h2 class="text-xl font-semibold">Instagram-Beiträge auf dieser Website</h2>
      <p>
        Im Abschnitt „Impressionen“ zeigen wir die neuesten Beiträge unseres Instagram-Kontos
        @simonostendorf.vtech. Instagram wird angeboten von der Meta Platforms Ireland Limited,
        Merrion Road, Dublin 4, D04 X2K5, Irland.
      </p>
      <p>
        Die Beiträge (Bilder, Bildbeschreibungen und Links) ruft unser Server regelmäßig über die
        Programmierschnittstelle (API) von Instagram ab. Die Bilder lädt er von den Servern von Meta
        (CDN) herunter. Er hält sie auf unserem Server vor und liefert sie von unserer eigenen
        Domain aus. Ihr Browser baut beim Betrachten der Seite keine Verbindung zu Servern von
        Instagram oder Meta auf, und es werden keine Daten über Ihren Besuch an Instagram oder Meta
        übermittelt. Bei diesem Abruf übermittelt unser Server lediglich seine eigene IP-Adresse
        und, an die API, unseren Zugangsschlüssel an Meta.
      </p>
      <p>
        Erst wenn Sie einen Link zu Instagram anklicken, öffnet sich Instagram in Ihrem Browser. Ab
        dann gilt die Datenschutzerklärung von Instagram:
        <a
          class="rounded-sm text-primary underline underline-offset-4 outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50"
          href="https://privacycenter.instagram.com/policy/"
          target="_blank"
          rel="noopener noreferrer"
          >https://privacycenter.instagram.com/policy/</a
        >.
      </p>
      <p>
        Die Darstellung der Beiträge erfolgt auf Grundlage von Art. 6 Abs. 1 lit. f DSGVO. Wir haben
        ein berechtigtes Interesse daran, unsere Arbeit anschaulich zu zeigen, ohne dabei Daten
        unserer Besucher an Dritte zu übermitteln.
      </p>
    </section>
    <section id="external-links" class="flex flex-col gap-3">
      <h2 class="text-xl font-semibold">Links zu Instagram, Facebook und WhatsApp</h2>
      <p>
        Auf dieser Website verlinken wir auf unsere Profile bei Instagram und Facebook sowie auf
        WhatsApp. Anbieter von Instagram und Facebook ist die Meta Platforms Ireland Limited,
        Merrion Road, Dublin 4, D04 X2K5, Irland, Anbieter von WhatsApp ist die WhatsApp Ireland
        Limited, Merrion Road, Dublin 4, D04 X2K5, Irland.
      </p>
      <p>
        Es handelt sich um einfache Links. Plugins, „Like“-Buttons oder andere Elemente dieser
        Dienste sind auf unserer Website nicht eingebunden, sodass beim Besuch unserer Website keine
        Daten an diese Anbieter übermittelt werden. Erst wenn Sie einen Link anklicken, werden Sie
        auf die Seite des jeweiligen Anbieters weitergeleitet; ab dann gelten dessen
        Datenschutzbestimmungen:
        <a
          class="rounded-sm text-primary underline underline-offset-4 outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50"
          href="https://privacycenter.instagram.com/policy/"
          target="_blank"
          rel="noopener noreferrer"
          >Instagram</a
        >,
        <a
          class="rounded-sm text-primary underline underline-offset-4 outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50"
          href="https://www.facebook.com/privacy/policy/"
          target="_blank"
          rel="noopener noreferrer"
          >Facebook</a
        >
        und
        <a
          class="rounded-sm text-primary underline underline-offset-4 outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50"
          href="https://www.whatsapp.com/legal/privacy-policy-eea"
          target="_blank"
          rel="noopener noreferrer"
          >WhatsApp</a
        >.
      </p>
      <p>
        Außerdem verlinken wir auf die Instagram-Profile von Bands und auf den Quellcode dieser
        Website bei GitHub. Auch das sind einfache Links. Die Anschrift von GitHub finden Sie in
        dessen Datenschutzhinweisen.
      </p>
      <p>
        Unter der WhatsApp-Nummer auf dieser Website betreiben wir ein WhatsApp-Business-Konto. Wenn
        Sie uns über WhatsApp schreiben, verarbeiten wir Ihre Telefonnummer und Ihre Nachricht wie
        im Abschnitt „Anfrage per E-Mail oder Telefon“ beschrieben. Die Nachricht wird dabei über
        die Server von WhatsApp übermittelt. Sobald Sie den Link anklicken, gelten die
        Datenschutzhinweise von WhatsApp. Alternativ können Sie uns auch per E-Mail oder Telefon
        kontaktieren.
      </p>
    </section>
  </div>
  <div v-else lang="en-US" class="flex flex-col gap-8">
    <section id="contact-form" class="flex flex-col gap-3">
      <h2 class="text-xl font-semibold">Contact form</h2>
      <p>
        When you submit the contact form, your browser sends your name, your email address and your
        message to our server. Our server sends us these details as an email. The website itself
        does not store them. The section "Inquiry by email or phone" applies to the further
        processing.
      </p>
      <p>
        Our server limits how many requests may come from one IP address in a short time. For this
        it holds your IP address temporarily in memory and does not write it to a disk in doing so.
        Your browser also solves a computing task set by our server before the form is submitted. No
        other service takes part in the spam protection. The basis is Art. 6(1)(f) GDPR. We have a
        legitimate interest in protecting the form against misuse.
      </p>
    </section>
    <section id="instagram-posts" class="flex flex-col gap-3">
      <h2 class="text-xl font-semibold">Instagram posts on this website</h2>
      <p>
        In the "Impressions" section, we display the latest posts from our Instagram account
        @simonostendorf.vtech. Instagram is provided by Meta Platforms Ireland Limited, Merrion
        Road, Dublin 4, D04 X2K5, Ireland.
      </p>
      <p>
        Our server regularly retrieves the posts (images, image descriptions and links) via
        Instagram's application programming interface (API). It downloads the images from Meta's
        servers (CDN). It holds them on our server and delivers them from our own domain. Your
        browser does not establish any connection to Instagram's or Meta's servers when viewing the
        page, and no data about your visit is transmitted to Instagram or Meta. In making this
        retrieval, our server only transmits its own IP address and, to the API, our access key to
        Meta.
      </p>
      <p>
        Only once you click on a link to Instagram does Instagram open in your browser. From that
        point, Instagram's privacy policy applies:
        <a
          class="rounded-sm text-primary underline underline-offset-4 outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50"
          href="https://privacycenter.instagram.com/policy/"
          target="_blank"
          rel="noopener noreferrer"
          >https://privacycenter.instagram.com/policy/</a
        >.
      </p>
      <p>
        The display of the posts is carried out on the basis of Art. 6(1)(f) GDPR. We have a
        legitimate interest in illustrating our work, without passing on our visitors' data to third
        parties in doing so.
      </p>
    </section>
    <section id="external-links" class="flex flex-col gap-3">
      <h2 class="text-xl font-semibold">Links to Instagram, Facebook and WhatsApp</h2>
      <p>
        On this website, we link to our profiles on Instagram and Facebook, and to WhatsApp. The
        provider of Instagram and Facebook is Meta Platforms Ireland Limited, Merrion Road, Dublin
        4, D04 X2K5, Ireland; the provider of WhatsApp is WhatsApp Ireland Limited, Merrion Road,
        Dublin 4, D04 X2K5, Ireland.
      </p>
      <p>
        These are simple links. Plugins, "like" buttons or other elements of these services are not
        embedded on our website, so no data is transmitted to these providers when you visit our
        website. Only once you click on a link are you forwarded to the respective provider's page;
        from that point, that provider's privacy policy applies:
        <a
          class="rounded-sm text-primary underline underline-offset-4 outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50"
          href="https://privacycenter.instagram.com/policy/"
          target="_blank"
          rel="noopener noreferrer"
          >Instagram</a
        >,
        <a
          class="rounded-sm text-primary underline underline-offset-4 outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50"
          href="https://www.facebook.com/privacy/policy/"
          target="_blank"
          rel="noopener noreferrer"
          >Facebook</a
        >
        and
        <a
          class="rounded-sm text-primary underline underline-offset-4 outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50"
          href="https://www.whatsapp.com/legal/privacy-policy-eea"
          target="_blank"
          rel="noopener noreferrer"
          >WhatsApp</a
        >.
      </p>
      <p>
        We also link to the Instagram profiles of bands and to the source code of this website on
        GitHub. These are simple links as well. You can find the address of GitHub in its privacy
        notice.
      </p>
      <p>
        We run a WhatsApp Business account under the WhatsApp number on this website. If you write
        to us via WhatsApp, we process your phone number and your message as described in the
        section "Inquiry by email or phone". The message is transmitted via WhatsApp's servers. Once
        you click the link, WhatsApp's privacy information applies. Alternatively, you can also
        contact us by email or phone.
      </p>
    </section>
  </div>
</template>
