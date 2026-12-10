// upupa_dart/test/src/services/base_service_test.dart
import 'dart:convert';

import 'package:http/http.dart' as http;
import 'package:test/test.dart';
import 'package:upupa_dart/src/client.dart';
import 'package:upupa_dart/src/exceptions.dart';
import 'package:upupa_dart/src/services/base_service.dart';

class _TestService extends BaseService {
  _TestService(super.client);
}

void main() {
  group('BaseService.handleResponse', () {
    late UpupaClient client;
    late _TestService service;

    setUp(() {
      client = UpupaClient('http://localhost:8090');
      service = _TestService(client);
    });

    tearDown(() {
      client.dispose();
    });

    test('returns null for 2xx response with empty body', () {
      final response = http.Response('', 204);
      expect(service.handleResponse(response), isNull);
    });

    test('decodes and returns JSON for 2xx response with valid JSON body', () {
      final payload = {'id': '123', 'active': true};
      final response = http.Response(jsonEncode(payload), 200);

      expect(service.handleResponse(response), payload);
    });

    test('returns raw body string for 2xx response when body is not JSON', () {
      final response = http.Response('plain text ok', 200);
      expect(service.handleResponse(response), 'plain text ok');
    });

    test('throws UpupaUnauthorizedException on 401 with server message', () {
      final response = http.Response(
        jsonEncode({'message': 'Invalid token'}),
        401,
      );

      expect(
        () => service.handleResponse(response),
        throwsA(
          isA<UpupaUnauthorizedException>()
              .having((e) => e.statusCode, 'statusCode', 401)
              .having((e) => e.message, 'message', 'Invalid token')
              .having((e) => e.response, 'response', {
                'message': 'Invalid token',
              }),
        ),
      );
    });

    test('throws UpupaForbiddenException on 403', () {
      final response = http.Response(
        jsonEncode({'message': 'Forbidden action'}),
        403,
      );

      expect(
        () => service.handleResponse(response),
        throwsA(
          isA<UpupaForbiddenException>()
              .having((e) => e.statusCode, 'statusCode', 403)
              .having((e) => e.message, 'message', 'Forbidden action'),
        ),
      );
    });

    test('throws UpupaNotFoundException on 404', () {
      final response = http.Response(
        jsonEncode({'message': 'Record not found'}),
        404,
      );

      expect(
        () => service.handleResponse(response),
        throwsA(
          isA<UpupaNotFoundException>()
              .having((e) => e.statusCode, 'statusCode', 404)
              .having((e) => e.message, 'message', 'Record not found'),
        ),
      );
    });

    test('throws UpupaServerException on 5xx responses', () {
      final response = http.Response(
        jsonEncode({'message': 'Database unavailable'}),
        503,
      );

      expect(
        () => service.handleResponse(response),
        throwsA(
          isA<UpupaServerException>()
              .having((e) => e.statusCode, 'statusCode', 503)
              .having((e) => e.message, 'message', 'Database unavailable'),
        ),
      );
    });

    test(
      'throws UpupaException with default message for non-JSON error body',
      () {
        final response = http.Response('Bad Request raw', 400);

        expect(
          () => service.handleResponse(response),
          throwsA(
            isA<UpupaException>()
                .having((e) => e.statusCode, 'statusCode', 400)
                .having(
                  (e) => e.message,
                  'message',
                  'Request failed with status code 400',
                )
                .having((e) => e.response, 'response', 'Bad Request raw'),
          ),
        );
      },
    );
  });
}
