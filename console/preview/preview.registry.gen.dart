import 'package:flutter/widgets.dart';

import 'package:retrovibed/designkit.dart' as ds;

import 'package:retrovibed/community/.previews.dart' as pre0;
import 'package:retrovibed/design.kit/.previews.dart' as pre1;
import 'package:retrovibed/discovery/.previews.dart' as pre2;
import 'package:retrovibed/downloads/.previews.dart' as pre3;
import 'package:retrovibed/ftux/.previews.dart' as pre4;
import 'package:retrovibed/library/.previews.dart' as pre5;
import 'package:retrovibed/lucene/.previews.dart' as pre6;
import 'package:retrovibed/media/.previews.dart' as pre7;
import 'package:retrovibed/meta/.previews.dart' as pre8;
import 'package:retrovibed/wireguard/.previews.dart' as pre9;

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
  () => ds.Accordion(description: Text("Community Detail - poster"), content: pre0.poster()),
  () => ds.Accordion(description: Text("Community List - owned and subscribed"), content: pre0.mixed()),
  () => ds.Accordion(description: Text("Compacting Menu"), content: pre1.compactingMenu()),
  () => ds.Accordion(description: Text("Confirmation"), content: pre1.confirmation()),
  () => ds.Accordion(description: Text("Daemon Dropdown"), content: pre8.daemonDropdown()),
  () => ds.Accordion(description: Text("Daemon Dropdown - readonly"), content: pre8.daemonDropdownReadonly()),
  () => ds.Accordion(description: Text("Discovery - Recent carousel"), content: pre2.recentCarousel()),
  () => ds.Accordion(description: Text("Discovery - Recommendations carousel"), content: pre2.recommendationsCarousel()),
  () => ds.Accordion(description: Text("FTUX Wireguard Setup"), content: pre4.wireguardSetup()),
  () => ds.Accordion(description: Text("FTUX Wireguard Setup - file picker open"), content: pre4.wireguardSetupPicking()),
  () => ds.Accordion(description: Text("FTUX Wireguard Setup - loading"), content: pre4.wireguardSetupLoading()),
  () => ds.Accordion(description: Text("FTUX Wireguard Setup - slow upload"), content: pre4.wireguardSetupUploading()),
  () => ds.Accordion(description: Text("FTUX Wireguard Setup - upload fails"), content: pre4.wireguardSetupFailure()),
  () => ds.Accordion(description: Text("Known Media Card"), content: pre5.card()),
  () => ds.Accordion(description: Text("Known Media Card - highlighted"), content: pre5.highlighted()),
  () => ds.Accordion(description: Text("Known Media Match"), content: pre5.matched()),
  () => ds.Accordion(description: Text("Known Media Match - failure"), content: pre5.matchfailure()),
  () => ds.Accordion(description: Text("Known Media Match - identified"), content: pre5.identified()),
  () => ds.Accordion(description: Text("Known Media Match - none"), content: pre5.unmatched()),
  () => ds.Accordion(description: Text("Lucene Queryer"), content: pre6.queryer()),
  () => ds.Accordion(description: Text("Player Control Resume"), content: pre7.resume()),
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
  () => ds.Accordion(description: Text("Upload Row"), content: pre8.available()),
  () => ds.Accordion(description: Text("Wireguard List"), content: pre9.populated()),
  () => ds.Accordion(description: Text("Wireguard List - empty"), content: pre9.empty()),
  () => ds.Accordion(description: Text("Wireguard List - loading"), content: pre9.loading()),
  () => ds.Accordion(description: Text("Wireguard List - loading then empty"), content: pre9.loadingEmpty()),
  () => ds.Accordion(description: Text("Wireguard List - loading then peers"), content: pre9.loadingPeers()),
  () => ds.Accordion(description: Text("Wireguard List - permission error"), content: pre9.unauthorized()),
  () => ds.Accordion(description: Text("Wireguard List - server error"), content: pre9.failure()),
  () => ds.Accordion(description: Text("Wireguard List - slow upload"), content: pre9.uploading()),
];
