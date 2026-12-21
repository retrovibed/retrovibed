// genre slug to uuid, the uuid is the md5 of ("genre", slug), and must match retroapi/ddiscapi/genre.go
// which has a test guarding the values.

const Map<String, String> musicGenres = {
  'rock': 'fe9b2146-bb6a-45ba-ee3f-7e924693bf8f',
  'pop': 'd0d9ddbc-5a93-ae27-ca14-8ae73c51feea',
  'jazz': '789cf9c1-e55c-e39e-3f5e-b0b6ec1451ff',
  'classical': 'e77cadc5-abb7-0814-f1a0-8b37172c34dc',
  'electronic': 'e32f7fcc-2463-371f-0e72-81d135af26d6',
  'hiphop': 'bcc97754-256f-6d44-a7f4-15b5746d7516',
  'metal': 'd555af57-8f02-9c1a-ccd7-d3a0ee68f8ef',
  'folk': 'af708c58-1b15-e03a-7a97-79e2fc314fdd',
  'blues': '6752b719-1d17-cb6c-0c62-9ede22802a1d',
  'country': 'cbb97699-16d3-1fe2-3ef3-efdbefdb9fb6',
  'reggae': '6a65e553-a7b2-40e1-b746-4e04166bcdaa',
  'ambient': 'bcb65bfd-14ae-d0d3-42c5-4be2d802715a',
  'soundtrack': '798f4559-e3e5-3acf-167e-d45c25022183',
  'punk': 'fb9303c6-9de8-9a76-e87c-60a7761da755',
  'rnb': 'b8bddd5d-799b-e8e3-33c0-4152c4379762',
  'soul': 'e766699b-c065-2139-7894-08269ce56939',
  'latin': '15827f61-292a-0738-fe2a-2f476fcf6113',
  'world': 'a98a262b-b532-318a-c767-623d5624e644',
  'experimental': '1a7c04c5-2014-8b43-59bc-8d3e128437ef',
};

const Map<String, String> videoGenres = {
  'action': 'b080634c-58b0-a03f-a936-2b2118b6681e',
  'adventure': '83c67d18-1a03-6fba-cb18-ec63f552c2bb',
  'animation': '31397faa-548a-24df-34cf-b028c5658882',
  'comedy': '2a50efed-c508-f9cf-54ed-4eaa13a3fb99',
  'crime': '49a4fd43-8d2d-cdc5-4f4b-2a164f719209',
  'documentary': '15fdaada-e0dd-9232-55b5-81de871355ed',
  'drama': 'dbfce37c-ec16-6081-2217-7c33ef54c47a',
  'family': 'f734cd41-f1cf-794c-1042-a952495e1f70',
  'fantasy': '225af603-e503-8bf2-3632-2753cce40676',
  'history': '83bd52be-b755-e66b-3631-83c18eb98ad8',
  'horror': '898a94a9-2a6b-b136-a762-0636c905af0b',
  'music': '8dcee89f-81fa-683e-d8f0-5897cd25c5d7',
  'mystery': '9845c72d-ba44-a84f-ea28-5421694a7f61',
  'romance': '9dd0dcaa-e9a8-37f0-28ad-2d3d59038445',
  'scifi': '99dd865a-3ad7-dd8a-bff5-55334c48ad22',
  'thriller': 'a69d8fed-d8b2-86c2-c4ef-a6f54d13a416',
  'war': 'be7ffd41-b25d-0ab8-0bb8-40203c44aaad',
  'western': '2457f6f6-720d-154a-fc0d-a1eb232a9f41',
  'reality': '154ca384-49ac-8816-b15b-4b162311ef2e',
  'news': 'e2bfb2fb-ac0a-bcc2-8d88-aebaae8b5594',
  'kids': '84626c8c-24d2-e847-205a-847c4e643259',
};

// the genres which apply to a mimex category (audio, video), anything else has none.
Map<String, String> genresFor(String category) {
  return switch (category) {
    'audio' => musicGenres,
    'video' => videoGenres,
    _ => const {},
  };
}
