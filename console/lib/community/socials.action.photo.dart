import 'dart:async';
import 'dart:io';

import 'package:material_ui/material_ui.dart';
import 'package:http/http.dart' as http;
import 'package:image_picker/image_picker.dart';
import 'package:permission_handler/permission_handler.dart';
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/design.kit/file.drop.well.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/mimex.dart' as mimex;
import 'api.dart';
import 'api.scope.dart';

typedef FnCapturePhoto = Future<XFile?> Function();
typedef FnCameraPermission = Future<bool> Function();

Future<XFile?> _camera() => ImagePicker().pickImage(source: ImageSource.camera);

// the manifest declares android.permission.CAMERA, so the capture intent needs the
// grant before it will hand anything back.
Future<bool> _cameraPermission() => Permission.camera.request().then((status) => status.isGranted);

// The photo action on a community card: uploads an image into the library and
// immediately publishes it to the community using that community's default
// publish mode. on desktop the image is picked from disk, or dropped onto the
// button. on mobile it is taken with the camera first, then published.
class SocialActionPhoto extends StatelessWidget {
  static const _icon = Icons.add_a_photo_outlined;
  static const _tooltip = "Publish a photo";

  final Community community;
  final FnCapturePhoto capture;
  final FnCameraPermission permission;

  const SocialActionPhoto(
    this.community, {
    super.key,
    this.capture = _camera,
    this.permission = _cameraPermission,
  });

  // the camera hands back a bare path, so sniff the mimetype the same way
  // FileDropWell does for picked and dropped files.
  Future<String> _mimetype(XFile photo) {
    final v = File(photo.path).openSync();
    return v
        .read(mimex.defaultMagicNumbersMaxLength)
        .then((v) => v.toList())
        .then((bits) => mimex.fromFile(photo.name, magicbits: bits))
        .whenComplete(v.closeSync);
  }

  Future<void> _publish(
    media.FnUploadRequest apiupload,
    FnPublishingPublish apipublish,
    List<httpx.Option> auth,
    String path,
    String name,
    String mimetype, {
    StreamSink<httpx.UploadProgress>? progress,
  }) {
    final abort = Completer<void>();
    return media.media
        .uploadable(path, name, mimetype, progress: progress, abort: abort)
        .then((f) {
          return apiupload(
            (method, url) => http.AbortableMultipartRequest(method, url, abortTrigger: abort.future)..files.add(f),
          );
        })
        .then((resp) {
          final req = PublishContentRequest(
            publishMode: community.defaultPublishMode,
            publishedContent: PublishedContent()
              ..communityId = community.id
              ..knownMediaId = resp.media.knownMediaId
              ..libraryId = resp.media.id,
          );

          return httpx.withRetry(() => apipublish(community.id, req, options: auth));
        })
        .then<void>((_) {})
        .catchError((_) {}, test: httpx.ErrorsTest.aborted);
  }

  @override
  Widget build(BuildContext context) {
    if (ds.Defaults.of(context).mobile) {
      return ds.LoadingIconButton(
        icon: const Icon(_icon),
        tooltip: _tooltip,
        onPressed: () {
          final messenger = ScaffoldMessenger.of(context);

          return permission().then<void>((granted) {
            if (!granted) {
              messenger.showSnackBar(
                const SnackBar(content: Text("camera access is required to publish a photo")),
              );
              return null;
            }

            return capture().then<void>((photo) {
              // the user backed out of the camera without taking anything.
              if (photo == null) return null;
              return _mimetype(photo).then(
                (mimetype) => _publish(
                  context.apimedia.media.upload,
                  context.apicommunity.publishing.publish,
                  [context.authz.meta.request],
                  photo.path,
                  photo.name,
                  mimetype,
                  progress: context.uploading.progress,
                ),
              );
            });
          });
        },
      );
    }

    return FileDropWell.icon(
      (evt, {progress}) {
        return Future.wait(
          evt.files.map(
            (f) => _publish(
              context.apimedia.media.upload,
              context.apicommunity.publishing.publish,
              [context.authz.meta.request],
              f.path,
              f.name,
              f.mimeType!,
              progress: context.uploading.progress,
            ),
          ),
        ).then((_) => null);
      },
      icon: _icon,
      tooltip: _tooltip,
      mimetypes: mimex.images,
    );
  }
}
