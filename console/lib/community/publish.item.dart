import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/media/media.pb.dart';
import 'package:retrovibed/media/media.known.pb.dart';
import 'api.dart';

enum PublishStatus {
  // not yet accepted by the daemon.
  pending,
  // accepted, or being sent. the daemon uploads it in the background.
  uploading,
  completed,
  failed,
}

// a library item on its way through the publish flow. owned by PublishContainer so that edits
// survive moving between the steps, it records outcomes while UploadScope tracks what is in flight.
class PublishItem {
  Media media;

  // the metadata being edited.
  Known known = Known();
  // the recorded metadata has been requested.
  bool requested = false;
  // known has been populated and can be edited.
  bool loaded = false;
  // known came from, or has been written to, the server.
  bool existing = false;
  // known has changes the server does not.
  bool edited = false;
  // known is recorded and linked to the media.
  bool saved = false;
  // was missing a title when last submitted.
  bool invalid = false;

  PublishMode publishMode;
  // the account to cross post to, blank when not cross posting.
  String oauthGoogleId = '';

  // what the daemon created, without an id until it has accepted the item.
  PublishedContent published = PublishedContent();
  PublishStatus status = PublishStatus.pending;
  Widget cause = ds.Cause.zero;

  PublishItem(this.media, {this.publishMode = PublishMode.UNLISTED});

  String get title => known.description.isEmpty ? media.description : known.description;
}
