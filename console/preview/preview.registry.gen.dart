import 'package:flutter/widgets.dart';

import 'package:retrovibed/designkit.dart' as ds;

import 'package:retrovibed/community/.previews.dart' as pre0;
import 'package:retrovibed/design.kit/.previews.dart' as pre1;
import 'package:retrovibed/discovery/.previews.dart' as pre2;
import 'package:retrovibed/downloads/.previews.dart' as pre3;
import 'package:retrovibed/library/.previews.dart' as pre4;
import 'package:retrovibed/lucene/.previews.dart' as pre5;
import 'package:retrovibed/media/.previews.dart' as pre6;
import 'package:retrovibed/meta/.previews.dart' as pre7;

final List<Widget Function()> discovered = [
  () => ds.Accordion(description: Text("Available Downloads"), content: pre3.available()),
  () => ds.Accordion(description: Text("Carousel"), content: pre1.carousel()),
  () => ds.Accordion(description: Text("Carousel - empty"), content: pre1.carouselEmpty()),
  () => ds.Accordion(description: Text("Carousel - loading"), content: pre1.carouselLoading()),
  () => ds.Accordion(description: Text("Carousel - permission error"), content: pre1.carouselPermission()),
  () => ds.Accordion(description: Text("Carousel - tap error"), content: pre1.carouselTapError()),
  () => ds.Accordion(description: Text("Community Content Display"), content: pre0.recent()),
  () => ds.Accordion(description: Text("Community Content Display - download"), content: pre0.download()),
  () => ds.Accordion(description: Text("Community Content Display - download fails (rate limited)"), content: pre0.downloadRateLimited()),
  () => ds.Accordion(description: Text("Community Content Display - download fails (server error)"), content: pre0.downloadServerError()),
  () => ds.Accordion(description: Text("Community List - owned and subscribed"), content: pre0.mixed()),
  () => ds.Accordion(description: Text("Compacting Menu"), content: pre1.compactingMenu()),
  () => ds.Accordion(description: Text("Daemon Dropdown"), content: pre7.daemonDropdown()),
  () => ds.Accordion(description: Text("Daemon Dropdown - readonly"), content: pre7.daemonDropdownReadonly()),
  () => ds.Accordion(description: Text("Discovery - Recent carousel"), content: pre2.recentCarousel()),
  () => ds.Accordion(description: Text("Discovery - Recommendations carousel"), content: pre2.recommendationsCarousel()),
  () => ds.Accordion(description: Text("Known Media Card"), content: pre4.card()),
  () => ds.Accordion(description: Text("Known Media Card - highlighted"), content: pre4.highlighted()),
  () => ds.Accordion(description: Text("Lucene Queryer"), content: pre5.queryer()),
  () => ds.Accordion(description: Text("Player Control Resume"), content: pre6.resume()),
  () => ds.Accordion(description: Text("Publish Content"), content: pre0.publish()),
  () => ds.Accordion(description: Text("Publish Content - progress"), content: pre0.publishProgress()),
  () => ds.Accordion(description: Text("Publish Content - uploading files"), content: pre0.publishUploading()),
  () => ds.Accordion(description: Text("Recent List"), content: pre2.recent()),
  () => ds.Accordion(description: Text("Search Tray"), content: pre1.searchtrays()),
  () => ds.Accordion(description: Text("Temporal Calendar"), content: pre1.temporalCalendar()),
  () => ds.Accordion(description: Text("Temporal Duration"), content: pre1.temporalDuration()),
  () => ds.Accordion(description: Text("Temporal Instance"), content: pre1.temporalInstance()),
  () => ds.Accordion(description: Text("Temporal Range"), content: pre1.temporalRange()),
  () => ds.Accordion(description: Text("Temporal Range Calendar"), content: pre1.temporalRangeCalendar()),
  () => ds.Accordion(description: Text("Transfers Button"), content: pre1.transfersButton()),
  () => ds.Accordion(description: Text("Transfers Button - error"), content: pre1.transfersButtonError()),
  () => ds.Accordion(description: Text("Transfers Icon"), content: pre1.transfersIcon()),
  () => ds.Accordion(description: Text("Transfers Row"), content: pre1.transfersRow()),
  () => ds.Accordion(description: Text("Upload Row"), content: pre7.available()),
];
