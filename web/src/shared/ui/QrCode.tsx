import { QRCodeSVG } from 'qrcode.react';

interface QrCodeProperties {
  /**
  What scanning it opens.
  */
  value: string;
  /**
  What it is for, for a screen reader: "Enrol link for Kitchen tablet".
  */
  label: string;
  /**
  Side in CSS pixels.
  */
  size?: number;
}

/**
A QR code, always dark on white with a quiet margin, whatever the theme or
scheme around it: a phone camera needs the contrast.
*/
export function QrCode({ value, label, size = 220 }: QrCodeProperties) {
  return (
    <QRCodeSVG
      value={value}
      size={size}
      title={label}
      role="img"
      level="M"
      marginSize={2}
      bgColor="#ffffff"
      fgColor="#000000"
    />
  );
}
