// upupa_dart/test/src/services/storage_service_test.dart
import 'dart:convert';
import 'dart:typed_data';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:test/test.dart';
import 'package:upupa_dart/upupa_dart.dart';

void main() {
  group('StorageService', () {
    test('buildFileUrl builds base URL and query parameters correctly', () {
      final client = UpupaClient('http://127.0.0.1:8090/');

      final plainUrl = client.storage.buildFileUrl(filename: 'photo.png');
      expect(plainUrl, 'http://127.0.0.1:8090/api/v1/files/photo.png');

      final thumbUri = Uri.parse(
        client.storage.buildFileUrl(
          filename: 'photo.png',
          thumb: true,
          width: 120,
          height: 80,
        ),
      );
      expect(thumbUri.path, '/api/v1/files/photo.png');
      expect(thumbUri.queryParameters, {'thumb': '1', 'w': '120', 'h': '80'});

      client.dispose();
    });

    test(
      'uploadFile sends multipart POST and returns parsed JSON map',
      () async {
        final mockClient = MockClient((request) async {
          expect(request.method, 'POST');
          expect(request.url.path, '/api/v1/files/upload');
          expect(
            request.headers['content-type'],
            contains('multipart/form-data'),
          );
          expect(request.body, contains('filename="avatar.png"'));
          expect(request.body, contains('fake-png-bytes'));

          return http.Response(
            jsonEncode({
              'filename': 'abc123_avatar.png',
              'original': 'avatar.png',
              'url': '/api/v1/files/abc123_avatar.png',
            }),
            201,
            headers: {'content-type': 'application/json'},
          );
        });

        final client = UpupaClient(
          'http://127.0.0.1:8090',
          httpClient: mockClient,
        );

        final result = await client.storage.uploadFile(
          bytes: Uint8List.fromList(utf8.encode('fake-png-bytes')),
          filename: 'avatar.png',
        );

        expect(result, isNotNull);
        expect(result!['filename'], 'abc123_avatar.png');
        expect(result['url'], '/api/v1/files/abc123_avatar.png');

        client.dispose();
      },
    );

    test('deleteFile sends DELETE request to /api/v1/files/filename', () async {
      final mockClient = MockClient((request) async {
        expect(request.method, 'DELETE');
        expect(request.url.path, '/api/v1/files/abc123_avatar.png');
        return http.Response('', 204);
      });

      final client = UpupaClient(
        'http://127.0.0.1:8090',
        httpClient: mockClient,
      );

      await client.storage.deleteFile('abc123_avatar.png');

      client.dispose();
    });
  });
}
