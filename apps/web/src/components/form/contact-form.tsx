'use client';
import { useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import ErrMsg from "../err-msg";
import type { ApiErrorBody } from "@/types/api";

type Status = "idle" | "sending" | "success" | "error";

/** Public contact form: POSTs JSON to /api/public/contact (same-origin rewrite). `website` is the spam honeypot. */
export default function ContactForm() {
    const t = useTranslations("contact");
    const [status, setStatus] = useState<Status>("idle");
    const [message, setMessage] = useState<string>("");
    const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});

    async function onSubmit(e: FormEvent<HTMLFormElement>) {
        e.preventDefault();
        const form = e.currentTarget;
        const fd = new FormData(form);
        const body = Object.fromEntries(fd.entries()) as Record<string, string>;
        setStatus("sending");
        setFieldErrors({});
        setMessage("");
        try {
            const res = await fetch("/api/public/contact", {
                method: "POST",
                headers: { "Content-Type": "application/json", Accept: "application/json" },
                body: JSON.stringify(body),
            });
            if (res.ok) {
                form.reset();
                setStatus("success");
                return;
            }
            const err = (await res.json().catch(() => null)) as ApiErrorBody | null;
            if (res.status === 422 && err?.fields) {
                setFieldErrors(err.fields);
            } else if (res.status === 429) {
                setMessage(t("tooMany"));
            } else {
                setMessage(t("error"));
            }
            setStatus("error");
        } catch {
            setMessage(t("error"));
            setStatus("error");
        }
    }

    const fieldError = (name: string) =>
        fieldErrors[name] ? (
            <div role="alert">
                <ErrMsg msg={fieldErrors[name]} />
            </div>
        ) : null;

    if (status === "success") {
        return (
            <div className="tp-contact-input-form" role="status">
                <h4>{t("success")}</h4>
            </div>
        );
    }

    return (
        <form id="contact-form" onSubmit={onSubmit} noValidate>
            <div className="tp-contact-input-form">
                <div className="row">
                    <div className="col-xl-6 col-lg-6">
                        <div className="tp-contact-input p-relative">
                            <label htmlFor="cf-name">{t("name")}</label>
                            <input id="cf-name" type="text" name="name" required maxLength={255} />
                            {fieldError("name")}
                        </div>
                    </div>
                    <div className="col-xl-6 col-lg-6">
                        <div className="tp-contact-input p-relative">
                            <label htmlFor="cf-email">{t("email")}</label>
                            <input id="cf-email" type="email" name="email" required maxLength={255} />
                            {fieldError("email")}
                        </div>
                    </div>
                    <div className="col-xl-6 col-lg-6">
                        <div className="tp-contact-input p-relative">
                            <label htmlFor="cf-phone">{t("phone")}</label>
                            <input id="cf-phone" type="text" name="phone" maxLength={50} />
                            {fieldError("phone")}
                        </div>
                    </div>
                    <div className="col-xl-6 col-lg-6">
                        <div className="tp-contact-input p-relative">
                            <label htmlFor="cf-subject">{t("subject")}</label>
                            <input id="cf-subject" type="text" name="subject" required maxLength={255} />
                            {fieldError("subject")}
                        </div>
                    </div>
                    <div className="col-xl-12">
                        <div className="tp-contact-input p-relative">
                            <label htmlFor="cf-message">{t("message")}</label>
                            <textarea id="cf-message" name="message" required maxLength={5000}></textarea>
                            {fieldError("message")}
                        </div>
                    </div>
                    {/* honeypot: hidden from people, bots tend to fill it */}
                    <div aria-hidden="true" style={{ position: "absolute", left: "-10000px", width: 1, height: 1, overflow: "hidden" }}>
                        <label htmlFor="cf-website">Website</label>
                        <input id="cf-website" type="text" name="website" tabIndex={-1} autoComplete="off" />
                    </div>
                    {status === "error" && message && (
                        <div className="col-xl-12" role="alert">
                            <ErrMsg msg={message} />
                        </div>
                    )}
                    <div className="tp-contact-btn">
                        <button type="submit" className="tp-btn-inner" disabled={status === "sending"}>
                            {status === "sending" ? t("sending") : t("send")}
                        </button>
                    </div>
                </div>
            </div>
        </form>
    );
}
