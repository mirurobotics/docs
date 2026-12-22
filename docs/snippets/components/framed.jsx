export const Framed = ({
    image,
    background,
    link,
    alt = "Framed content",
    borderWidth = "24px",
    outerRadius = "10px",
    innerRadius = "6px",
}) => {
    const expandEdges = (edges) => {
        const values = String(edges).trim().split(/\s+/);
        const [top, right = top, bottom = top, left = right] = values;
        return [top, right, bottom, left];
    };
    const isZero = (width) => parseFloat(width) === 0;
    const cutOutCorner = ({ position, radius }) => `radial-gradient(circle at ${position}, transparent ${radius}, black ${radius})`;
    const [top, right, bottom, left] = expandEdges(borderWidth);
    const radii = expandEdges(outerRadius);
    const corners = [
        { position: "0% 0%", radius: radii[0], paddings: [top, left] },
        { position: "100% 0%", radius: radii[1], paddings: [top, right] },
        { position: "100% 100%", radius: radii[2], paddings: [bottom, right] },
        { position: "0% 100%", radius: radii[3], paddings: [bottom, left] },
    ];
    const cornerMask = corners
        .filter(({ paddings }) => paddings.every(isZero))
        .map(cutOutCorner)
        .join(", ");
    const backgroundStyle = {
        position: "absolute",
        inset: 0,
        backgroundImage: `url(${background})`,
        backgroundSize: "cover",
        maskImage: cornerMask,
        WebkitMaskImage: cornerMask,
        maskComposite: "intersect",
        WebkitMaskComposite: "source-in",
    };
    const outerStyle = {
        display: "inline-block",
        position: "relative",
        borderRadius: outerRadius,
        overflow: "hidden",
    };
    const innerStyle = { borderRadius: innerRadius, overflow: "hidden", lineHeight: 0 };
    const imageProps = {
        src: image,
        alt,
        noZoom: Boolean(link),
        style: { display: "block", width: "100%", margin: 0, borderRadius: 0 },
    };
    const innerImage = <img {...imageProps} />;

    return (
        <div style={outerStyle}>
            {background && <div style={backgroundStyle} />}
            <div style={{ position: "relative", padding: borderWidth }}>
                <div style={innerStyle}>
                    {link ? (<a href={link}>{innerImage}</a>) : innerImage}
                </div>
            </div>
        </div>
    );
};
