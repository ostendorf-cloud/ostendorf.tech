// Generated from api/openapi.yaml by scripts/generate.ts. Do not edit.

export interface paths {
    "/v1/instagram": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List the latest Instagram posts
         * @description The posts in the memory of the service, newest first. The list is empty when the feed
         *     is unreachable, not configured or has not synced yet. An empty list is never cached.
         */
        get: operations["listInstagramPosts"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/instagram/{id}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Get the picture of a post
         * @description The bytes of the picture, with its content type and ETag. A matching If-None-Match gets 304.
         */
        get: operations["getInstagramImage"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/contact/challenge": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Get a proof of work challenge for the contact form
         * @description A signed challenge. The browser finds the number that makes the hash of salt and number
         *     equal the challenge and sends it back with the message. A challenge is valid for ten
         *     minutes, not before three seconds have passed, and once.
         */
        get: operations["getContactChallenge"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/contact": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Send a message through the contact form
         * @description Checks, in order: origin, whether the form is configured, content type, body, honeypot,
         *     the limit of the client, the fields, the proof of work, the ceiling of mails per hour.
         *     A filled honeypot answers success and sends nothing.
         */
        post: operations["sendContact"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/operator": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Get the facts of the operator of the site
         * @description The name, city, email and optional phone number of the operator, as configured.
         */
        get: operations["getOperator"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
}
export type webhooks = Record<string, never>;
export interface components {
    schemas: {
        /** @description The posts in memory, newest first. */
        InstagramPosts: {
            /**
             * @description The posts. Empty when there is nothing to show.
             * @example [
             *       {
             *         "id": "17900000000000001",
             *         "alt": "A stage with blue light",
             *         "permalink": "https://www.instagram.com/p/AbC123/"
             *       }
             *     ]
             */
            posts: components["schemas"]["InstagramPost"][];
        };
        /** @description One post. The picture is at /v1/instagram/{id}. */
        InstagramPost: {
            /**
             * @description The id to ask the picture with.
             * @example 17900000000000001
             */
            id: string;
            /**
             * @description Alternative text of the picture.
             * @example A stage with blue light
             */
            alt: string;
            /**
             * Format: uri
             * @description The post on Instagram.
             * @example https://www.instagram.com/p/AbC123/
             */
            permalink: string;
        };
        /** @description A signed proof of work challenge. */
        Challenge: {
            /**
             * @description The hash.
             * @example SHA-256
             * @enum {string}
             */
            algorithm: "SHA-256";
            /**
             * @description Hex SHA-256 of the salt followed by the number.
             * @example 7aba44f65b07c73ec9341d6a55222cbbb81ba74fe9cdc999c20aec23d242875c
             */
            challenge: string;
            /**
             * Format: int64
             * @description The highest number to try.
             * @example 300000
             */
            maxnumber: number;
            /**
             * @description A nonce with the expiry and the issue time, ending in an ampersand.
             * @example 00112233445566778899aabb?expires=1790000600&issued=1790000000&
             */
            salt: string;
            /**
             * @description Hex HMAC of the challenge.
             * @example 0e1d2c3b4a5968778695a4b3c2d1e0f00e1d2c3b4a5968778695a4b3c2d1e0f0
             */
            signature: string;
        };
        /** @description The challenge with the number that solves it. */
        Solution: {
            /**
             * @description The hash that was used.
             * @example SHA-256
             * @enum {string}
             */
            algorithm: "SHA-256";
            /**
             * @description The challenge as received.
             * @example 7aba44f65b07c73ec9341d6a55222cbbb81ba74fe9cdc999c20aec23d242875c
             */
            challenge: string;
            /**
             * Format: int64
             * @description The number found.
             * @example 4242
             */
            number: number;
            /**
             * @description The salt as received.
             * @example 00112233445566778899aabb?expires=1790000600&issued=1790000000&
             */
            salt: string;
            /**
             * @description The signature as received.
             * @example 0e1d2c3b4a5968778695a4b3c2d1e0f00e1d2c3b4a5968778695a4b3c2d1e0f0
             */
            signature: string;
        };
        /** @description A message from the contact form. */
        ContactRequest: {
            /**
             * @description At most 200 characters.
             * @example Erika Mustermann
             */
            name: string;
            /**
             * @description At most 254 characters, ASCII only.
             * @example erika@example.com
             */
            email: string;
            /**
             * @description At most 5000 characters.
             * @example Wir planen ein Fest im Mai.
             */
            message: string;
            /**
             * @description Honeypot. Humans leave it empty.
             * @example
             */
            website?: string;
            pow?: components["schemas"]["Solution"];
        };
        /** @description The operator of the site. */
        Operator: {
            /**
             * @description Name of the business.
             * @example Simon Ostendorf Veranstaltungstechnik
             */
            name: string;
            /**
             * @description City of the business.
             * @example Musterstadt
             */
            city: string;
            /**
             * @description Contact address.
             * @example kontakt@example.org
             */
            email: string;
            /**
             * @description Phone number. Left out when none is configured.
             * @example +49 123 456789
             */
            phone?: string;
        };
        /** @description An error in the shape of RFC 9457. */
        Problem: {
            /**
             * @description A stable code for programs.
             * @example invalid_fields
             */
            code: string;
            /**
             * @description The HTTP status.
             * @example 400
             */
            status: number;
            /**
             * @description A short title.
             * @example Invalid request
             */
            title: string;
            /**
             * @description A sentence for people.
             * @example The email address is not valid.
             */
            detail?: string;
            /**
             * @description A validation code per field: required, too_long, invalid_chars, non_ascii_email or invalid.
             * @example {
             *       "email": "invalid"
             *     }
             */
            fields?: {
                [key: string]: string;
            };
        };
    };
    responses: {
        /** @description No such resource (code not_found). */
        NotFound: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                /**
                 * @example {
                 *       "code": "not_found",
                 *       "status": 404,
                 *       "title": "Not found"
                 *     }
                 */
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /** @description The client is over its limit (code rate_limited). */
        TooManyRequests: {
            headers: {
                /** @description Seconds until the client may try again. */
                "Retry-After"?: number;
                [name: string]: unknown;
            };
            content: {
                /**
                 * @example {
                 *       "code": "rate_limited",
                 *       "status": 429,
                 *       "title": "Too many requests"
                 *     }
                 */
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /** @description The contact form is not configured (code not_configured). */
        Unavailable: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                /**
                 * @example {
                 *       "code": "not_configured",
                 *       "status": 503,
                 *       "title": "Service unavailable"
                 *     }
                 */
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
    };
    parameters: never;
    requestBodies: never;
    headers: never;
    pathItems: never;
}
export type $defs = Record<string, never>;
export interface operations {
    listInstagramPosts: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The posts. */
            200: {
                headers: {
                    /** @description One week for a list with posts, no-store for an empty list. */
                    "Cache-Control"?: string;
                    [name: string]: unknown;
                };
                content: {
                    /**
                     * @example {
                     *       "posts": [
                     *         {
                     *           "id": "17900000000000001",
                     *           "alt": "A stage with blue light",
                     *           "permalink": "https://www.instagram.com/p/AbC123/"
                     *         }
                     *       ]
                     *     }
                     */
                    "application/json": components["schemas"]["InstagramPosts"];
                };
            };
        };
    };
    getInstagramImage: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /**
                 * @description The id of a post from the list.
                 * @example 17900000000000001
                 */
                id: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The picture. */
            200: {
                headers: {
                    "Cache-Control"?: string;
                    ETag?: string;
                    [name: string]: unknown;
                };
                content: {
                    "image/jpeg": string;
                    "image/png": string;
                    "image/webp": string;
                };
            };
            /** @description The picture has not changed since the ETag of If-None-Match. */
            304: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            404: components["responses"]["NotFound"];
        };
    };
    getContactChallenge: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The challenge. */
            200: {
                headers: {
                    "Cache-Control"?: string;
                    [name: string]: unknown;
                };
                content: {
                    /**
                     * @example {
                     *       "algorithm": "SHA-256",
                     *       "challenge": "7aba44f65b07c73ec9341d6a55222cbbb81ba74fe9cdc999c20aec23d242875c",
                     *       "maxnumber": 300000,
                     *       "salt": "00112233445566778899aabb?expires=1790000600&issued=1790000000&",
                     *       "signature": "0e1d2c3b4a5968778695a4b3c2d1e0f00e1d2c3b4a5968778695a4b3c2d1e0f0"
                     *     }
                     */
                    "application/json": components["schemas"]["Challenge"];
                };
            };
            429: components["responses"]["TooManyRequests"];
            503: components["responses"]["Unavailable"];
        };
    };
    sendContact: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** @description The message and the solved challenge. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "name": "Erika Mustermann",
                 *       "email": "erika@example.com",
                 *       "message": "Wir planen ein Fest im Mai.",
                 *       "pow": {
                 *         "algorithm": "SHA-256",
                 *         "challenge": "7aba44f65b07c73ec9341d6a55222cbbb81ba74fe9cdc999c20aec23d242875c",
                 *         "number": 4242,
                 *         "salt": "00112233445566778899aabb?expires=1790000600&issued=1790000000&",
                 *         "signature": "0e1d2c3b4a5968778695a4b3c2d1e0f00e1d2c3b4a5968778695a4b3c2d1e0f0"
                 *       }
                 *     }
                 */
                "application/json": components["schemas"]["ContactRequest"];
            };
        };
        responses: {
            /** @description The message was sent, or dropped as spam. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            /**
             * @description A field is wrong (code invalid_fields, with fields), the body is not a valid
             *     submission (invalid_body) or the proof of work is missing or wrong (pow_required,
             *     pow_invalid, pow_expired, pow_too_fast, pow_replay).
             */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    /**
                     * @example {
                     *       "code": "invalid_fields",
                     *       "status": 400,
                     *       "title": "Invalid request",
                     *       "fields": {
                     *         "email": "invalid"
                     *       }
                     *     }
                     */
                    "application/problem+json": components["schemas"]["Problem"];
                };
            };
            /** @description The request comes from another origin (code cross_origin). */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["Problem"];
                };
            };
            /** @description The body is larger than 64 KiB (code body_too_large). */
            413: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["Problem"];
                };
            };
            /** @description The content type is not application/json (code unsupported_media_type). */
            415: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["Problem"];
                };
            };
            429: components["responses"]["TooManyRequests"];
            /**
             * @description The form is off (not_configured), busy (pow_busy), over its mail ceiling (mail_limit,
             *     with Retry-After) or the mail could not be sent (send_failed).
             */
            503: {
                headers: {
                    /** @description Seconds until the ceiling allows a mail again. Sent with mail_limit. */
                    "Retry-After"?: number;
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["Problem"];
                };
            };
        };
    };
    getOperator: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The operator. */
            200: {
                headers: {
                    "Cache-Control"?: string;
                    [name: string]: unknown;
                };
                content: {
                    /**
                     * @example {
                     *       "name": "Simon Ostendorf Veranstaltungstechnik",
                     *       "city": "Musterstadt",
                     *       "email": "kontakt@example.org",
                     *       "phone": "+49 123 456789"
                     *     }
                     */
                    "application/json": components["schemas"]["Operator"];
                };
            };
        };
    };
}
