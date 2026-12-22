/* global React */

/** Clips its chevron so it can't overflow the page; rotates it inline because Mintlify voids Tailwind's rotate-90. */
export const Dropdown = ({
    title,
    defaultOpen = false,
    children
}) => {
    const [isOpen, setIsOpen] = React.useState(defaultOpen);
    const chevron = {
        className: "transition-transform duration-200 opacity-50 flex-shrink-0",
        style: { transform: isOpen ? "rotate(90deg)" : undefined },
        width: "16",
        height: "16",
        viewBox: "0 0 16 16",
        fill: "none",
        stroke: "currentColor",
        strokeWidth: "2",
        strokeLinecap: "round",
        strokeLinejoin: "round",
    };

    return (
        <div>
            <button
                className="w-full flex justify-between items-center py-3 bg-transparent 
                border-none cursor-pointer text-left"
                onClick={() => setIsOpen(!isOpen)}
                aria-expanded={isOpen}
            >
                <span className="font-bold text-gray-100 text-md">
                    {title}
                </span>
                <span className="flex flex-shrink-0 w-4 h-4 overflow-hidden">
                    <svg {...chevron}>
                        <polyline points="6 4 10 8 6 12"></polyline>
                    </svg>
                </span>
            </button>

            {isOpen && (
                <div className="pb-3 space-y-4">
                    {React.Children.map(children, (child, i) => (
                        <div key={i}>{child}</div>
                    ))}
                </div>
            )}
        </div>
    );
};